open FlameGraphTypes

// Component for rendering a single node in the flamegraph
@react.component
let make = (~node: processedNode, ~totalHeight as _: int, ~nodeHeight: int, ~onNodeClick: string => unit, ~selectedNodeId: option<string>) => {
  let isSelected = switch selectedNodeId {
  | Some(id) => id == node.id
  | None => false
  }

  // Calculate position and dimensions
  let yPosition = node.depth * nodeHeight
  let rectHeight = nodeHeight - 1 // 1px gap between rows

  // Tooltip state
  let (showTooltip, setShowTooltip) = React.useState(_ => false)
  let (tooltipX, setTooltipX) = React.useState(_ => 0)
  let (tooltipY, setTooltipY) = React.useState(_ => 0)

  // Event handlers
  let handleMouseEnter = _ => setShowTooltip(_ => true)
  let handleMouseLeave = _ => setShowTooltip(_ => false)
  let handleMouseMove = (e: ReactEvent.Mouse.t) => {
    setTooltipX(_ => ReactEvent.Mouse.clientX(e) + 10)
    setTooltipY(_ => ReactEvent.Mouse.clientY(e) + 10)
  }
  let handleClick = _ => onNodeClick(node.id)

  // Tooltip content
  let tooltipContent = () => {
    <div
      className="absolute z-50 p-2 bg-gray-800 text-white rounded shadow-lg text-xs"
      style={ReactDOM.Style.make(
        ~left=`${Int.toString(tooltipX)}px`,
        ~top=`${Int.toString(tooltipY)}px`,
        ~maxWidth="300px",
        (),
      )}>
      <div className="font-bold">{node.name->React.string}</div>
      <div>{React.string("Hits: " ++ Int.toString(node.value))}</div>
      <div>{React.string("Percentage: " ++ Js.Float.toFixedWithPrecision(node.percentage *. 100.0, ~digits=2) ++ "%")}</div>
      {
        if node.location.function != "" {
          <div>{React.string("Function: " ++ node.location.function)}</div>
        } else {
          React.null
        }
      }
      <div>{React.string("File: " ++ node.location.filename)}</div>
      {
        if node.location.line > 0 {
          <div>{React.string("Line: " ++ Int.toString(node.location.line))}</div>
        } else {
          React.null
        }
      }
      <div>{React.string("Frame Type: " ++ node.location.frameType)}</div>
    </div>
  }

  <g>
    // Render the node rectangle
    <rect
      x={node.startX->Js.Float.toString ++ "%"}
      y={yPosition->Int.toString ++ "px"}
      width={node.width->Js.Float.toString ++ "%"}
      height={rectHeight->Int.toString ++ "px"}
      fill={node.color}
      stroke={isSelected ? "white" : "none"}
      strokeWidth={isSelected ? "2" : "0"}
      className="cursor-pointer hover:opacity-80 transition-opacity"
      onMouseEnter={handleMouseEnter}
      onMouseLeave={handleMouseLeave}
      onMouseMove={handleMouseMove}
      onClick={handleClick}
    />

    // Render the node label if there's enough space
    {
      if node.width > 3.0 {
        <text
          x={(node.startX +. 0.2)->Js.Float.toString ++ "%"}
          y={(yPosition + nodeHeight / 2 + 4)->Int.toString ++ "px"}
          fontSize="10"
          fill="white"
          className="pointer-events-none select-none"
          style={ReactDOM.Style.make(~textShadow="0 0 2px rgba(0,0,0,0.8)", ())}
        >
          {node.name->React.string}
        </text>
      } else {
        React.null
      }
    }

    // Render tooltip if hovering
    {showTooltip ? tooltipContent() : React.null}

    // Recursively render children
    {
      node.children
      ->Array.map(childNode => {
        // We can't directly reference the component recursively in ReScript
        // So we'll render the children as simple rectangles without recursion
        let childYPosition = childNode.depth * nodeHeight
        let childRectHeight = nodeHeight - 1

        <g key={childNode.id}>
          <rect
            x={childNode.startX->Js.Float.toString ++ "%"}
            y={childYPosition->Int.toString ++ "px"}
            width={childNode.width->Js.Float.toString ++ "%"}
            height={childRectHeight->Int.toString ++ "px"}
            fill={childNode.color}
            className="cursor-pointer hover:opacity-80 transition-opacity"
            onClick={_ => onNodeClick(childNode.id)}
          />
          {
            if childNode.width > 3.0 {
              <text
                x={(childNode.startX +. 0.2)->Js.Float.toString ++ "%"}
                y={(childYPosition + nodeHeight / 2 + 4)->Int.toString ++ "px"}
                fontSize="10"
                fill="white"
                className="pointer-events-none select-none"
                style={ReactDOM.Style.make(~textShadow="0 0 2px rgba(0,0,0,0.8)", ())}
              >
                {childNode.name->React.string}
              </text>
            } else {
              React.null
            }
          }
        </g>
      })
      ->React.array
    }
  </g>
}
