package main

import (
	"github.com/appwrite/mcp-server/config"
	"github.com/appwrite/mcp-server/models"
	tools_teams "github.com/appwrite/mcp-server/tools/teams"
	tools_account "github.com/appwrite/mcp-server/tools/account"
	tools_avatars "github.com/appwrite/mcp-server/tools/avatars"
	tools_storage "github.com/appwrite/mcp-server/tools/storage"
	tools_locale "github.com/appwrite/mcp-server/tools/locale"
	tools_functions "github.com/appwrite/mcp-server/tools/functions"
	tools_database "github.com/appwrite/mcp-server/tools/database"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_teams.CreateTeamsgetTool(cfg),
		tools_teams.CreateTeamsupdateTool(cfg),
		tools_teams.CreateTeamsdeleteTool(cfg),
		tools_account.CreateAccountcreateoauth2sessionTool(cfg),
		tools_avatars.CreateAvatarsgetqrTool(cfg),
		tools_storage.CreateStoragegetfilepreviewTool(cfg),
		tools_teams.CreateTeamsdeletemembershipTool(cfg),
		tools_teams.CreateTeamsupdatemembershiprolesTool(cfg),
		tools_account.CreateAccountcreateanonymoussessionTool(cfg),
		tools_teams.CreateTeamsupdatemembershipstatusTool(cfg),
		tools_account.CreateAccountdeleteTool(cfg),
		tools_account.CreateAccountgetTool(cfg),
		tools_account.CreateAccountcreateTool(cfg),
		tools_account.CreateAccountupdateemailTool(cfg),
		tools_locale.CreateLocalegetcurrenciesTool(cfg),
		tools_account.CreateAccountupdatenameTool(cfg),
		tools_account.CreateAccountcreateverificationTool(cfg),
		tools_account.CreateAccountupdateverificationTool(cfg),
		tools_account.CreateAccountdeletesessionTool(cfg),
		tools_account.CreateAccountgetsessionTool(cfg),
		tools_locale.CreateLocalegetTool(cfg),
		tools_storage.CreateStoragegetfiledownloadTool(cfg),
		tools_account.CreateAccountgetlogsTool(cfg),
		tools_account.CreateAccountdeletesessionsTool(cfg),
		tools_account.CreateAccountgetsessionsTool(cfg),
		tools_account.CreateAccountcreatesessionTool(cfg),
		tools_avatars.CreateAvatarsgetcreditcardTool(cfg),
		tools_avatars.CreateAvatarsgetflagTool(cfg),
		tools_locale.CreateLocalegetcountrieseuTool(cfg),
		tools_avatars.CreateAvatarsgetinitialsTool(cfg),
		tools_locale.CreateLocalegetcontinentsTool(cfg),
		tools_locale.CreateLocalegetcountriesTool(cfg),
		tools_storage.CreateStoragelistfilesTool(cfg),
		tools_avatars.CreateAvatarsgetimageTool(cfg),
		tools_account.CreateAccountcreatejwtTool(cfg),
		tools_functions.CreateFunctionslistexecutionsTool(cfg),
		tools_functions.CreateFunctionscreateexecutionTool(cfg),
		tools_avatars.CreateAvatarsgetfaviconTool(cfg),
		tools_database.CreateDatabasedeletedocumentTool(cfg),
		tools_database.CreateDatabasegetdocumentTool(cfg),
		tools_database.CreateDatabaseupdatedocumentTool(cfg),
		tools_storage.CreateStorageupdatefileTool(cfg),
		tools_storage.CreateStoragedeletefileTool(cfg),
		tools_storage.CreateStoragegetfileTool(cfg),
		tools_teams.CreateTeamsgetmembershipsTool(cfg),
		tools_teams.CreateTeamscreatemembershipTool(cfg),
		tools_locale.CreateLocalegetcountriesphonesTool(cfg),
		tools_teams.CreateTeamslistTool(cfg),
		tools_teams.CreateTeamscreateTool(cfg),
		tools_storage.CreateStoragegetfileviewTool(cfg),
		tools_account.CreateAccountcreaterecoveryTool(cfg),
		tools_account.CreateAccountupdaterecoveryTool(cfg),
		tools_avatars.CreateAvatarsgetbrowserTool(cfg),
		tools_functions.CreateFunctionsgetexecutionTool(cfg),
		tools_account.CreateAccountgetprefsTool(cfg),
		tools_account.CreateAccountupdateprefsTool(cfg),
		tools_locale.CreateLocalegetlanguagesTool(cfg),
		tools_account.CreateAccountupdatepasswordTool(cfg),
		tools_database.CreateDatabaselistdocumentsTool(cfg),
		tools_database.CreateDatabasecreatedocumentTool(cfg),
	}
}
