package yargs

// toTSType maps an OpenCLI spec type to a TypeScript type string.
func toTSType(t string, variadic bool) string {
	base := map[string]string{
		"string":  "string",
		"integer": "number",
		"boolean": "boolean",
		"number":  "number",
		"count":   "number",
	}[t]
	if base == "" {
		base = "string"
	}
	if variadic {
		return base + "[]"
	}
	return base
}
