package workflowpluginplatform

import (
	"embed"

	"github.com/GoCodeAlone/workflow/plugin"
	sdk "github.com/GoCodeAlone/workflow/plugin/external/sdk"
)

//go:embed plugin.json
var manifestFS embed.FS

// EmbeddedManifest returns the canonical plugin manifest embedded in the binary.
func EmbeddedManifest() *plugin.PluginManifest {
	content, err := manifestFS.ReadFile("plugin.json")
	if err != nil {
		panic(err)
	}
	return sdk.MustEmbedManifest(content)
}
