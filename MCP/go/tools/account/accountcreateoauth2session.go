package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/appwrite/mcp-server/config"
	"github.com/appwrite/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Accountcreateoauth2sessionHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		providerVal, ok := args["provider"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: provider"), nil
		}
		provider, ok := providerVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: provider"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["success"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("success=%v", val))
		}
		if val, ok := args["failure"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("failure=%v", val))
		}
		if val, ok := args["scopes"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("scopes=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/account/sessions/oauth2/%s%s", cfg.BaseURL, provider, queryString)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Fallback to single auth parameter
		if cfg.APIKey != "" {
			req.Header.Set("X-Appwrite-Project", cfg.APIKey)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateAccountcreateoauth2sessionTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_account_sessions_oauth2_provider",
		mcp.WithDescription("Create Account Session with OAuth2"),
		mcp.WithString("provider", mcp.Required(), mcp.Description("OAuth2 Provider. Currently, supported providers are: amazon, apple, bitbucket, bitly, box, discord, dropbox, facebook, github, gitlab, google, linkedin, microsoft, paypal, paypalSandbox, salesforce, slack, spotify, tradeshift, tradeshiftBox, twitch, vk, yahoo, yandex, wordpress.")),
		mcp.WithString("success", mcp.Description("URL to redirect back to your app after a successful login attempt.  Only URLs from hostnames in your project platform list are allowed. This requirement helps to prevent an [open redirect](https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")),
		mcp.WithString("failure", mcp.Description("URL to redirect back to your app after a failed login attempt.  Only URLs from hostnames in your project platform list are allowed. This requirement helps to prevent an [open redirect](https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html) attack against your project API.")),
		mcp.WithArray("scopes", mcp.Description("A list of custom OAuth2 scopes. Check each provider internal docs for a list of supported scopes.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Accountcreateoauth2sessionHandler(cfg),
	}
}
