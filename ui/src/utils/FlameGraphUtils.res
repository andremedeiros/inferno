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
let processFlameGraphData = (
  data: flameGraphData,
  totalHits: int,
  colorScheme: string
): array<processedNode> => {
  // Recursive function to process nodes
  let rec processNode = (node: flameGraphNode, depth: int, startX: float): processedNode => {
    let percentage = node.hits->Int.toFloat /. totalHits->Int.toFloat
    let width = percentage *. 100.0

    let name = getNodeName(node.location)
    let color = generateColor(node, colorScheme)

    // Safely handle potentially undefined children
    let processedChildren = switch node.children {
    | None => []
    | Some(children) =>
      children->Array.mapWithIndex((child, index) => {
        let childStartX = if index == 0 {
          startX
        } else {
          let previousWidth = ref(0.0)

          // Calculate width of previous siblings
          for i in 0 to index - 1 {
            let sibling = children->Array.getUnsafe(i)
            previousWidth.contents = previousWidth.contents +. (sibling.hits->Int.toFloat /. totalHits->Int.toFloat *. 100.0)
          }

          startX +. previousWidth.contents
        }

        processNode(child, depth + 1, childStartX)
      })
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
    children->Array.mapWithIndex((node, index) => {
      let startX = if index == 0 {
        0.0
      } else {
        let previousWidth = ref(0.0)

        // Calculate width of previous siblings
        for i in 0 to index - 1 {
          let sibling = children->Array.getUnsafe(i)
          previousWidth.contents = previousWidth.contents +. (sibling.hits->Int.toFloat /. totalHits->Int.toFloat *. 100.0)
        }

        previousWidth.contents
      }

      processNode(node, 0, startX)
    })
  | _ => []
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
      let filteredChildren = childrenResults->Array.filter(result => result != None)->Array.map(opt => opt->Option.getOr({
        ...node,
        children: [],
      }))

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
    results->Array.filter(result => result != None)->Array.map(opt => opt->Option.getOr({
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
    }))
  }
}
