// Bindings for the Fetch API

module Response = {
  type t

  @send external json: t => promise<'a> = "json"
  @send external text: t => promise<string> = "text"
  @get external ok: t => bool = "ok"
  @get external status: t => int = "status"
  @get external statusText: t => string = "statusText"
}

@val external fetch: string => promise<Response.t> = "fetch"
@val external fetchWithInit: (string, 'a) => promise<Response.t> = "fetch"
