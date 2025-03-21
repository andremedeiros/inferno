open FlameGraphTypes

@react.component
let make = () => {
  let (flameGraphDataArray, setFlameGraphDataArray) = React.useState(_ => [])
  let (selectedExecutableIndex, setSelectedExecutableIndex) = React.useState(_ => 0)
  let (error, setError) = React.useState(_ => None)
  let (loading, setLoading) = React.useState(_ => true)

  // Load the data from the API when the component mounts
  React.useEffect0(() => {
    let loadData = async () => {
      setLoading(_ => true)

      try {
        // Fetch data from the API
        let response = await Fetch.fetch("http://localhost:8080/api/locations")
        let data = await Fetch.Response.json(response)

        // Process the data using the decoders from FlameGraphService
        let locationsArray = data->Js.Json.decodeArray->Option.getOr([])

        // Group by executable ID
        let executables = Js.Dict.empty()

        locationsArray->Array.forEach(locationNode => {
          let dict = locationNode->Js.Json.decodeObject->Option.getOr(Js.Dict.empty())
          let executableJson = dict->Js.Dict.get("executable")

          // Process only if we have an executable
          switch executableJson {
          | Some(execJson) => {
              let execDict = switch execJson->Js.Json.decodeObject {
              | Some(d) => d
              | None => Js.Dict.empty()
              }
              let execId = FlameGraphService.getStringFromDict(execDict, "id")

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
            let dict = switch locationNode->Js.Json.decodeObject {
            | Some(d) => d
            | None => Js.Dict.empty()
            }
            let executableJson = dict->Js.Dict.get("executable")

            FlameGraphService.Decoders.decodeFlameGraphData(locationNode, executableJson)
          })

        setFlameGraphDataArray(_ => flameGraphDataArray)
        setError(_ => None)
      } catch {
      | exn => {
          let msg = switch exn {
          | Js.Exn.Error(e) => Js.Exn.message(e)->Option.getOr("Unknown error")
          | _ => "Unknown error"
          }
          setError(_ => Some(msg))
          setFlameGraphDataArray(_ => [])
        }
      }

      setLoading(_ => false)
    }

    loadData()->ignore

    None
  })

  // Handle executable selection change
  let handleExecutableChange = (e: ReactEvent.Form.t) => {
    let value = ReactEvent.Form.target(e)["value"]->Int.fromString->Option.getOr(0)
    setSelectedExecutableIndex(_ => value)
  }

  <div className="container mx-auto p-4">
    <header className="mb-6">
      <h1 className="text-3xl font-bold text-gray-800">
        {"Flamegraph Visualizer"->React.string}
      </h1>
      <p className="text-gray-600">
        {"Visualize profiling data with interactive flamegraphs"->React.string}
      </p>
    </header>
    <main>
      {if loading {
        <div className="flex justify-center items-center h-64">
          <div className="text-xl text-gray-600"> {"Loading..."->React.string} </div>
        </div>
      } else {
        switch (flameGraphDataArray->Array.length, error) {
        | (0, Some(errorMsg)) =>
          <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
            <p className="font-bold"> {"Error"->React.string} </p>
            <p> {errorMsg->React.string} </p>
          </div>
        | (0, None) =>
          <div className="bg-yellow-100 border border-yellow-400 text-yellow-700 px-4 py-3 rounded">
            <p> {"No data available"->React.string} </p>
          </div>
        | (_, _) =>
          <div>
            {React.string("" /* Executable selector */)}
            <div className="mb-4">
              <label
                htmlFor="executable-select"
                className="block text-sm font-medium text-gray-700 mb-1">
                {"Select Executable:"->React.string}
              </label>
              <select
                id="executable-select"
                value={Int.toString(selectedExecutableIndex)}
                onChange={handleExecutableChange}
                className="block w-full px-3 py-2 bg-white border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm">
                {flameGraphDataArray
                ->Belt.Array.mapWithIndex((i, d) => {
                  let execPath = switch d.executable {
                  | Some(exe) => exe.path
                  | None => `Executable ${Int.toString(i)}`
                  }
                  <option key={Int.toString(i)} value={Int.toString(i)}>
                    {React.string(execPath)}
                  </option>
                })
                ->React.array}
              </select>
            </div>
            {React.string("" /* Flamegraph visualization */)}
            {if (
              flameGraphDataArray->Array.length > 0 &&
                selectedExecutableIndex < flameGraphDataArray->Array.length
            ) {
              let data = flameGraphDataArray->Belt.Array.get(selectedExecutableIndex)
              switch data {
              | Some(flameGraphData) => <FlameGraph data=flameGraphData height=600 />
              | None => React.null
              }
            } else {
              React.null
            }}
          </div>
        }
      }}
    </main>
    <footer className="mt-8 pt-4 border-t border-gray-200 text-center text-gray-600 text-sm">
      <p>
        {"Flamegraph Visualizer - Built with ReScript, React, and Tailwind CSS"->React.string}
      </p>
    </footer>
  </div>
}
