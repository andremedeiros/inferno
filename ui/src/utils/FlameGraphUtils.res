open FlameGraphTypes

// Get a display name for a node based on its location
let getNodeName = (location: option<location>): string => {
  switch location {
  | Some(loc) => {
      let functionName = loc.function != "" ? loc.function : "unknown"
      let fileName = loc.filename != "" ? loc.filename : "unknown"

      if functionName != "unknown" {
        functionName
      } else {
        `${fileName}:${loc.address->Int.toString}`
      }
    }
  | None => "unknown"
  }
}

// Calculate the total hits in a tree
let rec calculateTotalHits = (node: flameGraphNode): int => {
  let childrenHits = ref(0)

  // Safely handle potentially undefined children
  switch node.children {
  | None => ()
  | Some(children) if children->Array.length > 0 =>
    children->Array.forEach(child => {
      childrenHits.contents = childrenHits.contents + calculateTotalHits(child)
    })
  | _ => ()
  }

  node.hits + childrenHits.contents
}

// Generate a color based on the node type and a value
let generateColor = (node: flameGraphNode, colorScheme: string): string => {
  let frameType = switch node.location {
  | Some(loc) => loc.frameType
  | None => ""
  }

  switch colorScheme {
  | "default" =>
    switch frameType {
    | "kernel" => "rgb(239, 68, 68)" // red-500
    | "native" => "rgb(59, 130, 246)" // blue-500
    | _ => "rgb(16, 185, 129)" // emerald-500
    }
  | "heat" =>
    // Generate a heat color based on the hits value
    // This is a simplified version - in a real app, you'd want to normalize this
    let intensity = Js.Math.min_float(1.0, node.hits->Int.toFloat /. 100.0)
    let r = Js.Math.floor(255.0 *. intensity)->Int.toString
    let g = Js.Math.floor(255.0 *. (1.0 -. intensity))->Int.toString
    let b = "50"
    `rgb(${r}, ${g}, ${b})`
  | _ => "rgb(107, 114, 128)" // gray-500
  }
}

// Process the flamegraph data for rendering
let processFlameGraphData = (data: flameGraphData, totalHits: int, colorScheme: string): array<
  processedNode,
> => {
  // Recursive function to process nodes
  let rec processNode = (
    node: flameGraphNode,
    depth: int,
    startX: float,
    parentWidth: float,
    isTopLevel: bool,
    ~parentNode: option<flameGraphNode>=None,
  ): processedNode => {
    // Calculate percentage based on total hits
    let percentage = node.hits->Int.toFloat /. totalHits->Int.toFloat

    // Width calculation
    let width = if isTopLevel {
      // Top level nodes use full width
      100.0
    } else {
      // For child nodes, calculate width based on parent's width and the node's proportion of parent's hits
      switch parentNode {
      | Some(parent) => {
          // Get parent's total hits from its children
          let parentChildrenTotalHits = switch parent.children {
          | Some(children) => {
              let total = ref(0)
              children->Array.forEach(child => {
                total.contents = total.contents + child.hits
              })
              total.contents
            }
          | None => parent.hits
          }

          // Calculate this node's percentage of parent's children hits
          let nodePercentage = if parentChildrenTotalHits > 0 {
            node.hits->Int.toFloat /. parentChildrenTotalHits->Int.toFloat
          } else {
            0.0
          }

          // Width is a percentage of parent's width
          nodePercentage *. parentWidth
        }
      | None => percentage *. 100.0 // Fallback if no parent
      }
    }

    let name = getNodeName(node.location)
    let color = generateColor(node, colorScheme)

    // Calculate total hits for this node's children
    let nodeChildrenTotalHits = switch node.children {
    | None => 0
    | Some(children) => {
        let total = ref(0)
        children->Array.forEach(child => {
          total.contents = total.contents + child.hits
        })
        total.contents
      }
    }

    // Safely handle potentially undefined children
    let processedChildren = switch node.children {
    | None => []
    | Some(children) => {
        // Calculate total hits for all children
        let totalChildrenHits = ref(0)
        children->Array.forEach(child => {
          totalChildrenHits.contents = totalChildrenHits.contents + child.hits
        })

        // Process each child
        children->Array.mapWithIndex((child, index) => {
          // Calculate child's percentage of parent's total children hits
          let childPercentage = if totalChildrenHits.contents > 0 {
            child.hits->Int.toFloat /. totalChildrenHits.contents->Int.toFloat
          } else {
            1.0 /. children->Array.length->Int.toFloat // Equal distribution if no hits
          }

          // Calculate child's width as a percentage of parent's width
          let childWidth = childPercentage *. width

          // Calculate child's starting position
          let childStartX = if index == 0 {
            startX
          } else {
            let previousWidth = ref(0.0)

            // Sum up widths of all previous siblings
            for i in 0 to index - 1 {
              let sibling = children->Array.getUnsafe(i)
              let siblingPercentage = if totalChildrenHits.contents > 0 {
                sibling.hits->Int.toFloat /. totalChildrenHits.contents->Int.toFloat
              } else {
                1.0 /. children->Array.length->Int.toFloat
              }
              previousWidth.contents = previousWidth.contents +. siblingPercentage *. width
            }

            startX +. previousWidth.contents
          }

          // Process the child node
          processNode(child, depth + 1, childStartX, childWidth, false, ~parentNode=Some(node))
        })
      }
    }

    {
      id: switch node.location {
      | Some(loc) => loc.id
      | None => Js.Date.now()->Js.Float.toString // Generate a unique ID if location is None
      },
      name,
      value: node.hits,
      percentage,
      depth,
      startX,
      width,
      color,
      location: switch node.location {
      | Some(loc) => loc
      | None => {
          // Create a default location if None
          id: Js.Date.now()->Js.Float.toString,
          parentId: "",
          executableId: "",
          htlHash: "",
          address: 0,
          folded: false,
          frameType: "",
          filename: "unknown",
          line: 0,
          function: "",
          memoryStart: 0,
          memoryLimit: 0,
          fileOffset: 0,
        }
      },
      children: processedChildren,
    }
  }

  // Process all top-level nodes
  // Safely handle potentially undefined children in data
  switch data.children {
  | None => []
  | Some(children) =>
    // Calculate total hits for top-level nodes
    let topLevelTotalHits = {
      let total = ref(0)
      children->Array.forEach(node => {
        total.contents = total.contents + node.hits
      })
      total.contents > 0 ? total.contents : totalHits
    }

    // If there's only one top-level node, it should take the full width
    if children->Array.length == 1 {
      [processNode(children->Array.getUnsafe(0), 0, 0.0, 100.0, true)]
    } else {
      // For multiple top-level nodes, calculate their widths proportionally
      // but ensure they collectively span 100% width
      children->Array.mapWithIndex((node, index) => {
        let nodePercentage = node.hits->Int.toFloat /. topLevelTotalHits->Int.toFloat
        let width = nodePercentage *. 100.0

        let startX = if index == 0 {
          0.0
        } else {
          let previousWidth = ref(0.0)

          // Calculate width of previous siblings
          for i in 0 to index - 1 {
            let sibling = children->Array.getUnsafe(i)
            let siblingPercentage = sibling.hits->Int.toFloat /. topLevelTotalHits->Int.toFloat
            previousWidth.contents = previousWidth.contents +. siblingPercentage *. 100.0
          }

          previousWidth.contents
        }

        processNode(node, 0, startX, width, true)
      })
    }
  | Some([]) => [] // Handle empty children array explicitly
  }
}

// Filter nodes based on a search term
let filterNodes = (nodes: array<processedNode>, searchTerm: string): array<processedNode> => {
  if searchTerm == "" {
    nodes
  } else {
    let searchTermLower = searchTerm->String.toLowerCase

    let rec filterNode = (node: processedNode): option<processedNode> => {
      let nameMatches = node.name->String.toLowerCase->String.includes(searchTermLower)

      // Process children
      let childrenResults = node.children->Array.map(filterNode)
      let filteredChildren =
        childrenResults
        ->Array.filter(result => result != None)
        ->Array.map(opt =>
          opt->Option.getOr({
            ...node,
            children: [],
          })
        )

      if nameMatches || filteredChildren->Array.length > 0 {
        Some({
          ...node,
          children: filteredChildren,
        })
      } else {
        None
      }
    }

    // Apply the filter to all nodes
    let results = nodes->Array.map(filterNode)
    results
    ->Array.filter(result => result != None)
    ->Array.map(opt =>
      opt->Option.getOr({
        id: "",
        name: "",
        value: 0,
        percentage: 0.0,
        depth: 0,
        startX: 0.0,
        width: 0.0,
        color: "",
        location: {
          id: "",
          parentId: "",
          executableId: "",
          htlHash: "",
          address: 0,
          folded: false,
          frameType: "",
          filename: "",
          line: 0,
          function: "",
          memoryStart: 0,
          memoryLimit: 0,
          fileOffset: 0,
        },
        children: [],
      })
    )
  }
}
