// Utility functions for working with the Result type

// Check if a result is Ok
let isOk = (result: result<'a, 'b>): bool => {
  switch result {
  | Ok(_) => true
  | Error(_) => false
  }
}

// Get the value from an Ok result
let getOk = (result: result<'a, 'b>): 'a => {
  switch result {
  | Ok(value) => value
  | Error(_) => failwith("Cannot get Ok value from Error result")
  }
}

// Get the error from an Error result
let getError = (result: result<'a, 'b>): 'b => {
  switch result {
  | Ok(_) => failwith("Cannot get Error value from Ok result")
  | Error(err) => err
  }
}

// Map a function over the Ok value
let map = (result: result<'a, 'b>, f: 'a => 'c): result<'c, 'b> => {
  switch result {
  | Ok(value) => Ok(f(value))
  | Error(err) => Error(err)
  }
}

// Map a function over the Error value
let mapError = (result: result<'a, 'b>, f: 'b => 'c): result<'a, 'c> => {
  switch result {
  | Ok(value) => Ok(value)
  | Error(err) => Error(f(err))
  }
}

// Bind a function that returns a result
let flatMap = (result: result<'a, 'b>, f: 'a => result<'c, 'b>): result<'c, 'b> => {
  switch result {
  | Ok(value) => f(value)
  | Error(err) => Error(err)
  }
}

// Get the value or a default
let getWithDefault = (result: result<'a, 'b>, default: 'a): 'a => {
  switch result {
  | Ok(value) => value
  | Error(_) => default
  }
}
