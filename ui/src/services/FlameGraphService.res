open FlameGraphTypes
open Fetch

// Helper functions for safely accessing JSON values
let getStringFromDict = (dict, key) => {
  switch dict->Js.Dict.get(key) {
  | Some(json) =>
    switch json->Js.Json.decodeString {
    | Some(str) => str
    | None => ""
    }
  | None => ""
  }
}

let getIntFromDict = (dict, key) => {
  switch dict->Js.Dict.get(key) {
  | Some(json) =>
    switch json->Js.Json.decodeNumber {
    | Some(num) => Int.fromFloat(num)
    | None => 0
    }
  | None => 0
  }
}

let getBoolFromDict = (dict, key) => {
  switch dict->Js.Dict.get(key) {
  | Some(json) =>
    switch json->Js.Json.decodeBoolean {
    | Some(bool) => bool
    | None => false
    }
  | None => false
  }
}

// JSON decoders for API response
module Decoders = {
  // Decode location from API response
  let decodeLocation = json => {
    let dict = switch json->Js.Json.decodeObject {
    | Some(d) => d
    | None => Js.Dict.empty()
    }

    {
      id: getStringFromDict(dict, "id"),
      parentId: getStringFromDict(dict, "parentId"),
      executableId: getStringFromDict(dict, "executableId"),
      htlHash: getStringFromDict(dict, "htlHash"),
      address: getIntFromDict(dict, "address"),
      folded: getBoolFromDict(dict, "folded"),
      frameType: getStringFromDict(dict, "frameType"),
      filename: getStringFromDict(dict, "filename"),
      line: getIntFromDict(dict, "line"),
      function: getStringFromDict(dict, "function"),
      memoryStart: getIntFromDict(dict, "memoryStart"),
      memoryLimit: getIntFromDict(dict, "memoryLimit"),
      fileOffset: getIntFromDict(dict, "fileOffset"),
    }
  }

  // Decode executable from API response
  let decodeExecutable = json => {
    let dict = switch json->Js.Json.decodeObject {
    | Some(d) => d
    | None => Js.Dict.empty()
    }

    {
      id: getStringFromDict(dict, "id"),
      hostId: getStringFromDict(dict, "hostId"),
      path: getStringFromDict(dict, "path"),
    }
  }

  // Recursively decode a flame graph node
  let rec decodeFlameGraphNode = json => {
    let dict = switch json->Js.Json.decodeObject {
    | Some(d) => d
    | None => Js.Dict.empty()
    }

    let location = dict->Js.Dict.get("location")
    let locationOpt = switch location {
    | Some(loc) => Some(decodeLocation(loc))
    | None => None
    }

    let hits = getIntFromDict(dict, "hits")

    let children = dict->Js.Dict.get("children")
    let childrenOpt = switch children {
    | Some(childrenJson) =>
      switch childrenJson->Js.Json.decodeArray {
      | Some(arr) => Some(arr->Array.map(decodeFlameGraphNode))
      | None => None
      }
    | None => None
    }

    {
      location: locationOpt,
      hits,
      children: childrenOpt,
    }
  }

  // Decode the root flame graph data
  let decodeFlameGraphData = (json, executableJson) => {
    let dict = switch json->Js.Json.decodeObject {
    | Some(d) => d
    | None => Js.Dict.empty()
    }

    let hits = getIntFromDict(dict, "hits")

    let children = dict->Js.Dict.get("children")
    let childrenOpt = switch children {
    | Some(childrenJson) =>
      switch childrenJson->Js.Json.decodeArray {
      | Some(arr) => Some(arr->Array.map(decodeFlameGraphNode))
      | None => None
      }
    | None => None
    }

    let executable = switch executableJson {
    | Some(json) => Some(decodeExecutable(json))
    | None => None
    }

    {
      hits,
      children: childrenOpt,
      executable,
    }
  }
}

// Load flamegraph data from the API
let loadFlameGraphData = async (): result<array<flameGraphData>, string> => {
  try {
    let response = await fetch("http://localhost:8080/api/locations")

    if !Response.ok(response) {
      Error(`Failed to load data: ${Response.statusText(response)}`)
    } else {
      let json = await Response.json(response)

      // The API returns an array of location nodes
      let locationsArray = json->Js.Json.decodeArray->Option.getOr([])

      // Group by executable ID
      let executables = Js.Dict.empty()

      locationsArray->Array.forEach(locationNode => {
        let dict = switch locationNode->Js.Json.decodeObject {
        | Some(d) => d
        | None => Js.Dict.empty()
        }

        let executableJson = dict->Js.Dict.get("executable")

        // Process only if we have an executable
        switch executableJson {
        | Some(execJson) => {
            let execDict = switch execJson->Js.Json.decodeObject {
            | Some(d) => d
            | None => Js.Dict.empty()
            }

            let execId = getStringFromDict(execDict, "id")

            if execId != "" {
              executables->Js.Dict.set(execId, locationNode)
            }
          }
        | None => ()
        }
      })

      // Convert to our flameGraphData type
      let flameGraphDataArray =
        executables
        ->Js.Dict.entries
        ->Array.map(((_, locationNode)) => {
          let dict = locationNode->Js.Json.decodeObject->Option.getOr(Js.Dict.empty())
          let executableJson = dict->Js.Dict.get("executable")

          Decoders.decodeFlameGraphData(locationNode, executableJson)
        })

      Ok(flameGraphDataArray)
    }
  } catch {
  | exn => {
      let errorMessage = switch exn {
      | Js.Exn.Error(e) => Js.Exn.message(e)->Option.getOr("Unknown error")
      | _ => "Unknown error"
      }
      Error(`Error loading data: ${errorMessage}`)
    }
  }
}
