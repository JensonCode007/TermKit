# Contributor tools

From a TermKit checkout, use the CLI built from this revision.

```sh
cd community
termkit create my-widget
termkit validate my-widget
termkit configure my-widget
go test ./my-widget
```

Creation makes a new directory and refuses to overwrite existing work. Edit the generated README, author, description, key hints and tests before submitting. Keep the folder and slug identical. Use the generated package name when importing the component.

## Try the controls

Open `component.json` and replace the generated properties array with the example below. Run `termkit configure my-widget` again. Tab moves between fields, arrows change choices and numbers, Ctrl+U clears text, and Esc closes the preview. Changes are temporary.

```json
[
  {"id":"message","type":"text","label":"Message","default":"Ready","limit":64},
  {"id":"speed","type":"number","label":"Delay (ms)","default":90,"min":40,"max":300,"step":10},
  {"id":"accent","type":"color","label":"Accent","default":"#6EE7AB"},
  {"id":"style","type":"select","label":"Style","default":"dots","options":[
    {"label":"Dots","value":"dots"},
    {"label":"Bars","value":"bars"}
  ]},
  {"id":"active","type":"boolean","label":"Active","default":true}
]
```

Schema version 2 accepts 1 to 32 properties. Use unique lower camel case IDs. Text limits count Unicode characters and default to 128. Numbers are integers. The default and maximum must land on a step from the minimum. Colors use six hexadecimal digits after #. Use labeled options for a custom palette. Select and color defaults must match an option value when options are supplied.

## Connect the Go model

The generated model implements Bubble Tea v2. Keep `New()` for defaults and accept your configuration in `NewWithConfig`. Add fields and behavior in Go to match any new JSON properties. Test them directly. The form displays JSON values and never compiles or runs contributor code. Only built-in editors such as [spinner](../components/spinner/component.json) have a live Go binding today. Try `termkit customize spinner` to see it animate and export source.

Validation checks v2 metadata, controls, Go syntax, package names and basic constructor and test structure. It cannot establish behavior or safety. Review code before running tests. Existing source-only manifests still work in the registry. Follow the [submission checklist](../CONTRIBUTING.md) for the browser preview and review process.
