package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// CountryList represents the CountryList schema from the OpenAPI specification
type CountryList struct {
	Countries []Country `json:"countries"` // List of countries.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// Session represents the Session schema from the OpenAPI specification
type Session struct {
	Oscode string `json:"osCode"` // Operating system code name. View list of [available options](https://github.com/appwrite/appwrite/blob/master/docs/lists/os.json).
	Provideruid string `json:"providerUid"` // Session Provider User ID.
	Expire int `json:"expire"` // Session expiration date in Unix timestamp.
	Clientengine string `json:"clientEngine"` // Client engine name.
	Clientname string `json:"clientName"` // Client name.
	Current bool `json:"current"` // Returns true if this the current user session.
	Devicebrand string `json:"deviceBrand"` // Device brand name.
	Osversion string `json:"osVersion"` // Operating system version.
	Clientcode string `json:"clientCode"` // Client code name. View list of [available options](https://github.com/appwrite/appwrite/blob/master/docs/lists/clients.json).
	Clientengineversion string `json:"clientEngineVersion"` // Client engine name.
	Ip string `json:"ip"` // IP in use when the session was created.
	Devicename string `json:"deviceName"` // Device name.
	Providertoken string `json:"providerToken"` // Session Provider Token.
	Clienttype string `json:"clientType"` // Client type.
	Userid string `json:"userId"` // User ID.
	Id string `json:"$id"` // Session ID.
	Provider string `json:"provider"` // Session Provider.
	Clientversion string `json:"clientVersion"` // Client version.
	Countrycode string `json:"countryCode"` // Country two-character ISO 3166-1 alpha code.
	Devicemodel string `json:"deviceModel"` // Device model name.
	Osname string `json:"osName"` // Operating system name.
	Countryname string `json:"countryName"` // Country name.
}

// DocumentList represents the DocumentList schema from the OpenAPI specification
type DocumentList struct {
	Sum int `json:"sum"` // Total sum of items in the list.
	Documents []Document `json:"documents"` // List of documents.
}

// Locale represents the Locale schema from the OpenAPI specification
type Locale struct {
	Ip string `json:"ip"` // User IP address.
	Continent string `json:"continent"` // Continent name. This field support localization.
	Continentcode string `json:"continentCode"` // Continent code. A two character continent code "AF" for Africa, "AN" for Antarctica, "AS" for Asia, "EU" for Europe, "NA" for North America, "OC" for Oceania, and "SA" for South America.
	Country string `json:"country"` // Country name. This field support localization.
	Countrycode string `json:"countryCode"` // Country code in [ISO 3166-1](http://en.wikipedia.org/wiki/ISO_3166-1) two-character format
	Currency string `json:"currency"` // Currency code in [ISO 4217-1](http://en.wikipedia.org/wiki/ISO_4217) three-character format
	Eu bool `json:"eu"` // True if country is part of the Europian Union.
}

// Rule represents the Rule schema from the OpenAPI specification
type Rule struct {
	DefaultField string `json:"default"` // Rule default value.
	List []string `json:"list"` // List of allowed values
	Collection string `json:"$collection"` // Rule Collection.
	Key string `json:"key"` // Rule key.
	Id string `json:"$id"` // Rule ID.
	Array bool `json:"array"` // Is array?
	Label string `json:"label"` // Rule label.
	Required bool `json:"required"` // Is required?
	TypeField string `json:"type"` // Rule type. Possible values:
}

// Language represents the Language schema from the OpenAPI specification
type Language struct {
	Code string `json:"code"` // Language two-character ISO 639-1 codes.
	Name string `json:"name"` // Language name.
	Nativename string `json:"nativeName"` // Language native name.
}

// Team represents the Team schema from the OpenAPI specification
type Team struct {
	Id string `json:"$id"` // Team ID.
	Datecreated int `json:"dateCreated"` // Team creation date in Unix timestamp.
	Name string `json:"name"` // Team name.
	Sum int `json:"sum"` // Total sum of team members.
}

// Tag represents the Tag schema from the OpenAPI specification
type Tag struct {
	Size string `json:"size"` // The code size in bytes.
	Id string `json:"$id"` // Tag ID.
	Command string `json:"command"` // The entrypoint command in use to execute the tag code.
	Datecreated int `json:"dateCreated"` // The tag creation date in Unix timestamp.
	Functionid string `json:"functionId"` // Function ID.
}

// Continent represents the Continent schema from the OpenAPI specification
type Continent struct {
	Code string `json:"code"` // Continent two letter code.
	Name string `json:"name"` // Continent name.
}

// LanguageList represents the LanguageList schema from the OpenAPI specification
type LanguageList struct {
	Sum int `json:"sum"` // Total sum of items in the list.
	Languages []Language `json:"languages"` // List of languages.
}

// Jwt represents the Jwt schema from the OpenAPI specification
type Jwt struct {
	Jwt string `json:"jwt"` // JWT encoded string.
}

// Currency represents the Currency schema from the OpenAPI specification
type Currency struct {
	Symbol string `json:"symbol"` // Currency symbol.
	Symbolnative string `json:"symbolNative"` // Currency native symbol.
	Code string `json:"code"` // Currency code in [ISO 4217-1](http://en.wikipedia.org/wiki/ISO_4217) three-character format.
	Decimaldigits int `json:"decimalDigits"` // Number of decimal digits.
	Name string `json:"name"` // Currency name.
	Nameplural string `json:"namePlural"` // Currency plural name
	Rounding float32 `json:"rounding"` // Currency digit rounding.
}

// Collection represents the Collection schema from the OpenAPI specification
type Collection struct {
	Permissions map[string]interface{} `json:"$permissions"` // Collection permissions.
	Datecreated int `json:"dateCreated"` // Collection creation date in Unix timestamp.
	Dateupdated int `json:"dateUpdated"` // Collection creation date in Unix timestamp.
	Name string `json:"name"` // Collection name.
	Rules []Rule `json:"rules"` // Collection rules.
	Id string `json:"$id"` // Collection ID.
}

// Document represents the Document schema from the OpenAPI specification
type Document struct {
	Collection string `json:"$collection"` // Collection ID.
	Id string `json:"$id"` // Document ID.
	Permissions map[string]interface{} `json:"$permissions"` // Document permissions.
}

// PhoneList represents the PhoneList schema from the OpenAPI specification
type PhoneList struct {
	Phones []Phone `json:"phones"` // List of phones.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// Token represents the Token schema from the OpenAPI specification
type Token struct {
	Userid string `json:"userId"` // User ID.
	Id string `json:"$id"` // Token ID.
	Expire int `json:"expire"` // Token expiration date in Unix timestamp.
	Secret string `json:"secret"` // Token secret key. This will return an empty string unless the response is returned using an API key or as part of a webhook payload.
}

// Membership represents the Membership schema from the OpenAPI specification
type Membership struct {
	Roles []string `json:"roles"` // User list of roles
	Confirm bool `json:"confirm"` // User confirmation status, true if the user has joined the team or false otherwise.
	Email string `json:"email"` // User email address.
	Userid string `json:"userId"` // User ID.
	Joined int `json:"joined"` // Date, the user has accepted the invitation to join the team in Unix timestamp.
	Name string `json:"name"` // User name.
	Teamid string `json:"teamId"` // Team ID.
	Id string `json:"$id"` // Membership ID.
	Invited int `json:"invited"` // Date, the user has been invited to join the team in Unix timestamp.
}

// MembershipList represents the MembershipList schema from the OpenAPI specification
type MembershipList struct {
	Memberships []Membership `json:"memberships"` // List of memberships.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// FileList represents the FileList schema from the OpenAPI specification
type FileList struct {
	Files []File `json:"files"` // List of files.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// Permissions represents the Permissions schema from the OpenAPI specification
type Permissions struct {
	Write []string `json:"write"` // Write permissions.
	Read []string `json:"read"` // Read permissions.
}

// Function represents the Function schema from the OpenAPI specification
type Function struct {
	Vars string `json:"vars"` // Function environment variables.
	Dateupdated int `json:"dateUpdated"` // Function update date in Unix timestamp.
	Scheduleprevious int `json:"schedulePrevious"` // Function next scheduled execution date in Unix timestamp.
	Timeout int `json:"timeout"` // Function execution timeout in seconds.
	Id string `json:"$id"` // Function ID.
	Runtime string `json:"runtime"` // Function execution runtime.
	Tag string `json:"tag"` // Function active tag ID.
	Permissions map[string]interface{} `json:"$permissions"` // Function permissions.
	Datecreated int `json:"dateCreated"` // Function creation date in Unix timestamp.
	Status string `json:"status"` // Function status. Possible values: disabled, enabled
	Events []string `json:"events"` // Function trigger events.
	Name string `json:"name"` // Function name.
	Schedule string `json:"schedule"` // Function execution schedult in CRON format.
	Schedulenext int `json:"scheduleNext"` // Function next scheduled execution date in Unix timestamp.
}

// User represents the User schema from the OpenAPI specification
type User struct {
	Prefs map[string]interface{} `json:"prefs"` // User preferences as a key-value object
	Registration int `json:"registration"` // User registration date in Unix timestamp.
	Status int `json:"status"` // User status. 0 for Unactivated, 1 for active and 2 is blocked.
	Id string `json:"$id"` // User ID.
	Email string `json:"email"` // User email address.
	Emailverification bool `json:"emailVerification"` // Email verification status.
	Name string `json:"name"` // User name.
	Passwordupdate int `json:"passwordUpdate"` // Unix timestamp of the most recent password update
}

// Error represents the Error schema from the OpenAPI specification
type Error struct {
	Code string `json:"code"` // Error code.
	Message string `json:"message"` // Error message.
	Version string `json:"version"` // Server version number.
}

// Log represents the Log schema from the OpenAPI specification
type Log struct {
	Time int `json:"time"` // Log creation time in Unix timestamp.
	Event string `json:"event"` // Event name.
	Clientversion string `json:"clientVersion"` // Client version.
	Devicename string `json:"deviceName"` // Device name.
	Ip string `json:"ip"` // IP session in use when the session was created.
	Clientcode string `json:"clientCode"` // Client code name. View list of [available options](https://github.com/appwrite/appwrite/blob/master/docs/lists/clients.json).
	Clientengineversion string `json:"clientEngineVersion"` // Client engine name.
	Osversion string `json:"osVersion"` // Operating system version.
	Countrycode string `json:"countryCode"` // Country two-character ISO 3166-1 alpha code.
	Osname string `json:"osName"` // Operating system name.
	Clientengine string `json:"clientEngine"` // Client engine name.
	Clientname string `json:"clientName"` // Client name.
	Devicebrand string `json:"deviceBrand"` // Device brand name.
	Clienttype string `json:"clientType"` // Client type.
	Countryname string `json:"countryName"` // Country name.
	Devicemodel string `json:"deviceModel"` // Device model name.
	Oscode string `json:"osCode"` // Operating system code name. View list of [available options](https://github.com/appwrite/appwrite/blob/master/docs/lists/os.json).
}

// Execution represents the Execution schema from the OpenAPI specification
type Execution struct {
	Status string `json:"status"` // The status of the function execution. Possible values can be: `waiting`, `processing`, `completed`, or `failed`.
	Stderr string `json:"stderr"` // The script stderr output string. Logs the last 4,000 characters of the execution stderr output
	Functionid string `json:"functionId"` // Function ID.
	Stdout string `json:"stdout"` // The script stdout output string. Logs the last 4,000 characters of the execution stdout output.
	Time float32 `json:"time"` // The script execution time in seconds.
	Id string `json:"$id"` // Execution ID.
	Datecreated int `json:"dateCreated"` // The execution creation date in Unix timestamp.
	Exitcode int `json:"exitCode"` // The script exit code.
	Trigger string `json:"trigger"` // The trigger that caused the function to execute. Possible values can be: `http`, `schedule`, or `event`.
}

// SessionList represents the SessionList schema from the OpenAPI specification
type SessionList struct {
	Sessions []Session `json:"sessions"` // List of sessions.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// LogList represents the LogList schema from the OpenAPI specification
type LogList struct {
	Logs []Log `json:"logs"` // List of logs.
}

// Preferences represents the Preferences schema from the OpenAPI specification
type Preferences struct {
}

// CurrencyList represents the CurrencyList schema from the OpenAPI specification
type CurrencyList struct {
	Currencies []Currency `json:"currencies"` // List of currencies.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// Phone represents the Phone schema from the OpenAPI specification
type Phone struct {
	Code string `json:"code"` // Phone code.
	Countrycode string `json:"countryCode"` // Country two-character ISO 3166-1 alpha code.
	Countryname string `json:"countryName"` // Country name.
}

// ContinentList represents the ContinentList schema from the OpenAPI specification
type ContinentList struct {
	Continents []Continent `json:"continents"` // List of continents.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// Country represents the Country schema from the OpenAPI specification
type Country struct {
	Code string `json:"code"` // Country two-character ISO 3166-1 alpha code.
	Name string `json:"name"` // Country name.
}

// ExecutionList represents the ExecutionList schema from the OpenAPI specification
type ExecutionList struct {
	Executions []Execution `json:"executions"` // List of executions.
	Sum int `json:"sum"` // Total sum of items in the list.
}

// File represents the File schema from the OpenAPI specification
type File struct {
	Mimetype string `json:"mimeType"` // File mime type.
	Name string `json:"name"` // File name.
	Signature string `json:"signature"` // File MD5 signature.
	Sizeoriginal int `json:"sizeOriginal"` // File original size in bytes.
	Id string `json:"$id"` // File ID.
	Permissions map[string]interface{} `json:"$permissions"` // File permissions.
	Datecreated int `json:"dateCreated"` // File creation date in Unix timestamp.
}

// TeamList represents the TeamList schema from the OpenAPI specification
type TeamList struct {
	Sum int `json:"sum"` // Total sum of items in the list.
	Teams []Team `json:"teams"` // List of teams.
}
