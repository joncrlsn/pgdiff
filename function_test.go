package main

func ExampleFunctionSchema_Drop() {
	functions := FunctionSchema{rows: FunctionRows{
		{"schema_name": "public", "function_name": "refresh", "identity_arguments": ""},
		{"schema_name": "public", "function_name": "refresh", "identity_arguments": "id integer, text"},
	}}
	functions.Drop()
	functions.NextRow()
	functions.Drop()

	// Output:
	// -- Note that CASCADE in the statement below will also drop any triggers depending on this function.
	// DROP FUNCTION public.refresh() CASCADE;
	// -- Note that CASCADE in the statement below will also drop any triggers depending on this function.
	// DROP FUNCTION public.refresh(id integer, text) CASCADE;
}
