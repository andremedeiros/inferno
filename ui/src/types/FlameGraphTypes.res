// Types for the flamegraph data structure

// Location information for a stack frame
type rec location = {
  id: string,
  parentId: string,
  executableId: string,
  htlHash: string,
  address: int,
  folded: bool,
  frameType: string,
  filename: string,
  line: int,
  function: string,
  memoryStart: int,
  memoryLimit: int,
  fileOffset: int,
}

// Executable information
type executable = {
  id: string,
  hostId: string,
  path: string,
}

// Node in the flamegraph
type rec flameGraphNode = {
  location: option<location>,
  hits: int,
  children: option<array<flameGraphNode>>,
}

// Root of the flamegraph data
type flameGraphData = {
  hits: int,
  children: option<array<flameGraphNode>>,
  executable: option<executable>,
}

// Processed node for rendering
type rec processedNode = {
  id: string,
  name: string,
  value: int,
  percentage: float,
  depth: int,
  startX: float,
  width: float,
  color: string,
  location: location,
  children: array<processedNode>,
}

// View state for the flamegraph
type viewState = {
  selectedNodeId: option<string>,
  searchTerm: string,
  colorScheme: string,
  zoomLevel: float,
  panOffset: float,
}
