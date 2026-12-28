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

The generated model implements Bubble Tea v2. Keep `New()` for defaults and implement `NewWithConfig(c Config)` returning the same model type. Keep initialization in `NewWithConfig` because export replaces the body of `New()`. Add exported fields to the Go struct for every property you add to the manifest.

| Manifest property | Config field type |
| --- | --- |
| text, select, color | `string` holding the chosen value |
| boolean | `bool` |
| number | `int` or `time.Duration` in milliseconds |

IDs match field names without regard to case. A JSON tag can rename a field. The [spinner](../components/spinner/component.go) maps its `style` property to `Frames` with a JSON tag. Fields without a property receive their Go zero value.

## Run a trusted local component

`termkit configure DIR` previews the form without running the component. **Review the Go source before using live mode.** The compiled program runs with your user account's permissions and can access files, environment variables and the network. The temporary build directory provides no sandbox.

From the repository root, try the spinner or a freshly generated widget.

```sh
termkit live components/spinner --trust
termkit live community/my-widget --trust
```

Live mode needs Go 1.27.5 or later. It builds a single local `component.go` with TermKit's pinned dependencies and cgo disabled. The first build may download dependencies. The component's own module, other Go files and test files are excluded from the build. Restart the command after editing Go or JSON files.

Use Tab to move and the arrow keys to change a choice. Editing a value creates a fresh model without recompiling. Press **F2** to send keys to the component and **Esc** to return to editing. Press **Ctrl+S** and then **Enter** to save editable Go source under `ui/<folder>/component.go` in your working directory. Export saves the configuration, excluding transient state such as the current animation frame. Choose another folder to keep multiple variants.

Validation checks v2 metadata, controls, Go syntax, package names and basic constructor and test structure. It cannot establish behavior or safety. Review code before running tests. Existing source-only manifests still work in the registry. Follow the [submission checklist](../CONTRIBUTING.md) for the browser preview and review process.
