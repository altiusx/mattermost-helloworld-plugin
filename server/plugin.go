package main

import (
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// HelloWorldPlugin is the main plugin struct.
// It embeds MattermostPlugin to get the API and Helpers fields automatically.
type HelloWorldPlugin struct {
    plugin.MattermostPlugin
}

// OnActivate is called when the plugin is enabled.
// We use it to register our slash command.
func (p *HelloWorldPlugin) OnActivate() error {
    p.API.LogInfo("HelloWorldPlugin OnActivate called")
    err := p.API.RegisterCommand(&model.Command{
        Trigger:          "hello",
        DisplayName:      "Hello World",
        Description:      "Responds with Hello, World!",
        AutoComplete:     true,
        AutoCompleteDesc: "Say hello",
    })
    if err != nil {
        p.API.LogError("Failed to register command", "error", err.Error())
        return err
    }
    p.API.LogInfo("HelloWorldPlugin /hello command registered successfully")
    return nil
}

// ExecuteCommand is called whenever a user runs a slash command.
// We check if it's our /hello command and respond.
func (p *HelloWorldPlugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
    p.API.LogInfo("ExecuteCommand called", "command", args.Command)
    
    if strings.TrimSpace(args.Command) == "/hello" {
        return &model.CommandResponse{
            ResponseType: model.CommandResponseTypeInChannel,
            Text:         "Hello, World! 👋",
        }, nil
    }

    return &model.CommandResponse{}, nil
}

func main() {
    plugin.ClientMain(&HelloWorldPlugin{})
}