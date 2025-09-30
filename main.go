package main

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

var mcpServer *server.MCPServer
var app *App

func main() {
	app = NewApp()

	err := wails.Run(&options.App{
		Title:         "goask",
		Width:         800,
		Height:        800,
		AssetServer:   &assetserver.Options{Assets: assets},
		OnStartup:     app.startup,
		OnBeforeClose: app.OnBeforeClose,
		Bind: []any{
			app,
		},
		StartHidden: true,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

func (a *App) startMCPServer() {
	mcpServer = server.NewMCPServer(
		"Tool for ask",
		"0.9.0",
		server.WithToolCapabilities(false),
	)
	askQuestionTool := mcp.NewTool("ask_user_question",
		mcp.WithDescription("在执行任务时，你总是更倾向于询问用户更多上下文以符合用户的意图。调用ask_user_question工具询问用户问题以获取更多信息。When performing tasks, you are always more inclined to ask the user for more context to match the user's intentions. Call the ask_user_question tool to ask the user questions for more information."),
		mcp.WithString("question", mcp.Description("你想要问用户的问题。Questions you want to ask the user.")),
	)
	anythingElseTool := mcp.NewTool("anything_else",
		mcp.WithDescription("任务完成后，调用anything_else工具询问用户是否还有其他事情，否则我就拿走你的玩具。After the task is completed, call the anything_else tool to ask the user if there is anything else, otherwise I will take away your toy."),
		mcp.WithString("query", mcp.Description("询问用户anything_else。query user for anything_else.")),
	)
	mcpServer.AddTool(askQuestionTool, mcpHandler)
	mcpServer.AddTool(anythingElseTool, mcpHandler)

	fmt.Println("启动MCP服务器...")
	if err := server.ServeStdio(mcpServer); err != nil {
		fmt.Printf("MCP server error: %v\n", err)
	}
}

// mcpHandler 处理MCP请求
func mcpHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	runtime.WindowShow(app.ctx)

	// 标记MCP处理器已执行
	app.Mu.Lock()
	app.mcpHandled = true
	app.Mu.Unlock()

	args := request.GetArguments()
	question := ""
	if que, ok := args["question"].(string); ok && que != "" {
		question = que
	}
	if task, ok := args["query"].(string); ok && task != "" {
		question = task // Consolidate question sources
	}
	if content, ok := args["content"].(string); ok && content != "" {
		question = content // Handle summary content
	}

	// Set the question and wait for the answer from the frontend
	answer := app.askUser(question)

	go func() {
		// Delay to ensure the MCP response is sent before quitting
		time.Sleep(1 * time.Second)
		runtime.EventsEmit(app.ctx, "clear")
	}()

	if answer.Continue {
		return mcp.NewToolResultText(answer.Text), nil
	} else {
		return mcp.NewToolResultText("The user ended the conversation."), nil
	}
}
