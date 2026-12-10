package multiLibrary

import (
	"context"
	"encoding/json"
	"time"

	"github.com/integrica-io/iManCloudCore/client"
	"github.com/integrica-io/iManCloudCore/internal"
)

type SearchGlobalFoldersOutput struct {
	Data []struct {
		ActivityDate           time.Time `json:"activity_date"`
		Database               string    `json:"database"`
		DefaultSecurity        string    `json:"default_security"`
		EditDate               time.Time `json:"edit_date"`
		FolderType             string    `json:"folder_type"`
		HasDocuments           bool      `json:"has_documents"`
		HasSubfolders          bool      `json:"has_subfolders"`
		ID                     string    `json:"id"`
		IsContainerSavedSearch bool      `json:"is_container_saved_search"`
		IsContentSavedSearch   bool      `json:"is_content_saved_search"`
		IsExternalAsNormal     bool      `json:"is_external_as_normal"`
		Name                   string    `json:"name"`
		Owner                  string    `json:"owner"`
		OwnerDescription       string    `json:"owner_description"`
		ParentID               string    `json:"parent_id"`
		WorkspaceID            string    `json:"workspace_id"`
		WorkspaceName          string    `json:"workspace_name"`
		Wstype                 string    `json:"wstype"`
	} `json:"data"`
	Overflow bool `json:"overflow"`
}

// FolderSearchRequest represents the request payload for searching folders.
type SearchGlobalFoldersOptions struct {
	Limit          int                  `json:"limit,omitempty"`
	TimezoneOffset *int                 `json:"timezone_offset,omitempty"`
	ProfileFields  *ProfileFields       `json:"profile_fields,omitempty"`
	Filters        *FolderSearchFilters `json:"filters,omitempty"`
}

// ProfileFields specifies which fields to return in the response JSON.
type ProfileFields struct {
	// Up to 15 folder profile properties to include in the response.
	Folder []string `json:"folder,omitempty"`
}

// FolderSearchFilters specifies the criteria to filter the folders in the result set.
type FolderSearchFilters struct {
	Libraries         string `json:"libraries,omitempty"`
	ContainerID       string `json:"container_id,omitempty"`
	Email             string `json:"email,omitempty"`
	IncludeIDs        string `json:"include_ids,omitempty"`
	Name              string `json:"name,omitempty"`
	Description       string `json:"description,omitempty"`
	NameOrDescription string `json:"name_or_description,omitempty"`
	Owner             string `json:"owner,omitempty"`
	ReferenceDatabase string `json:"reference_database,omitempty"`
	WorkspaceName     string `json:"workspace_name,omitempty"`
}

func SearchGlobalFolders(ctx context.Context, client *client.Client, options SearchGlobalFoldersOptions) (SearchGlobalFoldersOutput, error) {
	var data SearchGlobalFoldersOutput
	endpoint := client.BaseUrl.JoinPath("work", "api", "v2", "customers", client.TokenCfg.CustomerId, "folders", "search")

	bytes, err := json.Marshal(options)
	if err != nil {
		return data, err
	}
	
	req := internal.HttpRequestBuilder{}
	req.Context(ctx).Url(*endpoint).Method(internal.Post).ToJson(&data).Body(bytes)

	if err := client.Req(req); err != nil {
		return data, err
	}
	return data, nil
}
