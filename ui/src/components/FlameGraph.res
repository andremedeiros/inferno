open FlameGraphTypes
open FlameGraphUtils

// Component for rendering the entire flamegraph
@react.component
let make = (~data: flameGraphData, ~height: option<int>=?, ~nodeHeight: option<int>=?, ~colorScheme: option<string>=?) => {
  // Default values
  let height = height->Option.getOr(500)
  let nodeHeight = nodeHeight->Option.getOr(20)
  let colorScheme = colorScheme->Option.getOr("default")

  // State
  let (selectedNodeId, setSelectedNodeId) = React.useState(_ => None)
  let (searchTerm, setSearchTerm) = React.useState(_ => "")
  let (zoomLevel, setZoomLevel) = React.useState(_ => 1.0)
  let (panOffset, setPanOffset) = React.useState(_ => 0.0)

  // Calculate total hits
  let totalHits = React.useMemo1(() => {
    let total = ref(0)
    switch data.children {
    | None => ()
    | Some(children) =>
      children->Array.forEach(node => {
        total.contents = total.contents + calculateTotalHits(node)
      })
    }
    total.contents
  }, [data])

  // Process data for rendering
  let processedNodes = React.useMemo3(() => {
    processFlameGraphData(data, totalHits, colorScheme)
  }, (data, totalHits, colorScheme))

  // Filter nodes based on search term
  let filteredNodes = React.useMemo2(() => {
    filterNodes(processedNodes, searchTerm)
  }, (processedNodes, searchTerm))

  // Calculate max depth
  let maxDepth = React.useMemo1(() => {
    let rec getMaxDepth = (nodes: array<processedNode>, currentDepth: int): int => {
      let maxChildDepth = ref(currentDepth)

      nodes->Array.forEach(node => {
        let childDepth = getMaxDepth(node.children, currentDepth + 1)
        maxChildDepth.contents = Js.Math.max_int(maxChildDepth.contents, childDepth)
      })

      maxChildDepth.contents
    }

    getMaxDepth(filteredNodes, 0)
  }, [filteredNodes])

  // Calculate total height needed
  let totalHeight = (maxDepth + 1) * nodeHeight

  // Handle node click
  let handleNodeClick = (nodeId: string) => {
    setSelectedNodeId(prev => {
      switch prev {
      | Some(id) if id == nodeId => None
      | _ => Some(nodeId)
      }
    })
  }

  // Handle search input
  let handleSearchChange = (e: ReactEvent.Form.t) => {
    let value = ReactEvent.Form.target(e)["value"]
    setSearchTerm(_ => value)
  }

  // Handle zoom controls
  let handleZoomIn = _ => {
    setZoomLevel(prev => Js.Math.min_float(prev *. 1.2, 10.0))
  }

  let handleZoomOut = _ => {
    setZoomLevel(prev => Js.Math.max_float(prev /. 1.2, 0.1))
  }

  let handleResetZoom = _ => {
    setZoomLevel(_ => 1.0)
    setPanOffset(_ => 0.0)
  }

  // Handle pan
  let handlePanLeft = _ => {
    setPanOffset(prev => prev -. 10.0)
  }

  let handlePanRight = _ => {
    setPanOffset(prev => prev +. 10.0)
  }

  <div className="flex flex-col w-full">
    {React.string("") /* Controls */}
    <div className="flex flex-wrap items-center gap-4 mb-4 p-2 bg-gray-100 rounded">
      <div className="flex items-center">
        <label htmlFor="search" className="mr-2 text-sm font-medium">
          {"Search:"->React.string}
        </label>
        <input
          id="search"
          type_="text"
          value={searchTerm}
          onChange={handleSearchChange}
          className="px-2 py-1 border border-gray-300 rounded text-sm"
          placeholder="Function or filename"
        />
      </div>

      <div className="flex items-center gap-1">
        <button
          onClick={handleZoomIn}
          className="px-2 py-1 bg-gray-200 rounded text-sm hover:bg-gray-300"
          title="Zoom In"
        >
          {"+"->React.string}
        </button>
        <button
          onClick={handleZoomOut}
          className="px-2 py-1 bg-gray-200 rounded text-sm hover:bg-gray-300"
          title="Zoom Out"
        >
          {"-"->React.string}
        </button>
        <button
          onClick={handleResetZoom}
          className="px-2 py-1 bg-gray-200 rounded text-sm hover:bg-gray-300"
          title="Reset Zoom"
        >
          {"Reset"->React.string}
        </button>
      </div>

      <div className="flex items-center gap-1">
        <button
          onClick={handlePanLeft}
          className="px-2 py-1 bg-gray-200 rounded text-sm hover:bg-gray-300"
          title="Pan Left"
        >
          {"←"->React.string}
        </button>
        <button
          onClick={handlePanRight}
          className="px-2 py-1 bg-gray-200 rounded text-sm hover:bg-gray-300"
          title="Pan Right"
        >
          {"→"->React.string}
        </button>
      </div>

      <div className="ml-auto text-sm">
        {React.string("Total samples: " ++ Int.toString(totalHits))}
      </div>
    </div>

    {React.string("") /* SVG Container */}
    <div
      className="relative overflow-hidden border border-gray-300 rounded"
      style={ReactDOM.Style.make(~height=`${Int.toString(height)}px`, ())}
    >
      <svg
        width="100%"
        height={`${Int.toString(totalHeight)}px`}
        style={ReactDOM.Style.make(
          ~transform=`scale(${Js.Float.toString(zoomLevel)}) translateX(${Js.Float.toString(panOffset)}px)`,
          ~transformOrigin="0 0",
          ~transition="transform 0.2s ease",
          (),
        )}
      >
        {
          filteredNodes
          ->Array.map(node => {
            <FlameGraphNode
              key={node.id}
              node
              totalHeight
              nodeHeight
              onNodeClick={handleNodeClick}
              selectedNodeId
            />
          })
          ->React.array
        }
      </svg>

      {React.string("") /* Legend */}
      <div className="absolute bottom-2 right-2 bg-white p-2 rounded shadow-md text-xs">
        <div className="font-bold mb-1">{"Legend:"->React.string}</div>
        <div className="flex items-center">
          <div className="w-3 h-3 bg-red-500 mr-1" />
          {"Kernel"->React.string}
        </div>
        <div className="flex items-center">
          <div className="w-3 h-3 bg-blue-500 mr-1" />
          {"Native"->React.string}
        </div>
        <div className="flex items-center">
          <div className="w-3 h-3 bg-emerald-500 mr-1" />
          {"Other"->React.string}
        </div>
      </div>
    </div>

    {React.string("") /* Details panel for selected node */}
    {
      switch selectedNodeId {
      | Some(id) => {
          let selectedNode = {
            let rec findNode = (nodes: array<processedNode>): option<processedNode> => {
              switch nodes->Array.find(node => node.id == id) {
              | Some(node) => Some(node)
              | None => {
                  let foundInChildren = ref(None)

                  // Search in children
                  let i = ref(0)
                  while (foundInChildren.contents == None && i.contents < nodes->Array.length) {
                    let node = nodes->Array.getUnsafe(i.contents)
                    foundInChildren.contents = findNode(node.children)
                    i.contents = i.contents + 1
                  }

                  foundInChildren.contents
                }
              }
            }

            findNode(filteredNodes)
          }

          switch selectedNode {
          | Some(node) => {
              <div className="mt-4 p-4 bg-gray-100 rounded">
                <h3 className="text-lg font-semibold">{node.name->React.string}</h3>
                <div className="grid grid-cols-2 gap-2 mt-2">
                  <div>{React.string("Hits: " ++ Int.toString(node.value))}</div>
                  <div>{React.string("Percentage: " ++ Js.Float.toFixedWithPrecision(node.percentage *. 100.0, ~digits=2) ++ "%")}</div>
                  <div>{React.string("Frame Type: " ++ node.location.frameType)}</div>
                  <div>{React.string("Filename: " ++ node.location.filename)}</div>
                  {
                    if node.location.function != "" {
                      <div>{React.string("Function: " ++ node.location.function)}</div>
                    } else {
                      React.null
                    }
                  }
                  {
                    if node.location.line > 0 {
                      <div>{React.string("Line: " ++ Int.toString(node.location.line))}</div>
                    } else {
                      React.null
                    }
                  }
                  <div>{React.string("Address: 0x" ++ Int.toString(node.location.address, ~radix=16))}</div>
                </div>
              </div>
            }
          | None => React.null
          }
        }
      | None => React.null
      }
    }
  </div>
}
