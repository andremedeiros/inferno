open FlameGraphTypes
open Fetch

// Load flamegraph data from the API
let loadFlameGraphData = async (): result<array<flameGraphData>, string> => {
  try {
    let response = await fetch("http://localhost:8080/api/locations")

    if !Response.ok(response) {
      Error(`Failed to load data: ${Response.statusText(response)}`)
    } else {
      let json = await Response.json(response)

      // The API returns a map of executable IDs to LocationNode objects
      // We need to convert this to an array of flameGraphData objects
      let executables = json->Obj.magic->Js.Dict.entries

      let flameGraphDataArray = executables->Array.map(((_, executableRoot)) => {
        let root = executableRoot->Obj.magic

        // Convert to our flameGraphData type
        {
          hits: root.hits,
          children: Some(
            root.children->Array.map(child => {
              let childObj = child->Obj.magic
              {
                location: Some(childObj.location),
                hits: childObj.hits,
                children: if Js.typeof(childObj.children) === "undefined" {
                  None
                } else {
                  Some(childObj.children->Obj.magic)
                },
              }
            }),
          ),
          executable: root.executable,
        }
      })

      Ok(flameGraphDataArray)
    }
  } catch {
  | exn => {
      let jsExn = exn->Obj.magic
      Error(`Error loading data: ${jsExn->Js.Exn.message->Option.getOr("Unknown error")}`)
    }
  }
}
