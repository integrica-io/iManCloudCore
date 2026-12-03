package library

import (
	"context"

	"github.com/google/go-querystring/query"
	"github.com/integrica-io/iManCloudCore/client"
	"github.com/integrica-io/iManCloudCore/internal"
)

func UnlockDocument(ctx context.Context, client *client.Client, libraryId string, docId string, options *UnlockDocumentOptions) error {
	endpoint := client.BaseUrl.JoinPath("work", "api", "v2", "customers", client.TokenCfg.CustomerId, "libraries", libraryId, "documents", docId, "lock")

	if options != nil {
		values, err := query.Values(options)
		if err != nil {
			return  err
		}
		endpoint.RawQuery = values.Encode()
	}

	req := internal.HttpRequestBuilder{}
	req.Context(ctx).Url(*endpoint).Method(internal.Delete)

	if err := client.Req(req); err != nil {
		return err
	}
	
	return nil
}

type UnlockDocumentOptions struct {
	Comments 			string 	`url:"comments,omitempty"`
	CurrentCoauthorOnly bool 	`url:"current_coauthor_only,omitempty"`
}
