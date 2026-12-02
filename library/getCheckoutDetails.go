package library

import (
	"context"
	"fmt"
	"time"

	"github.com/integrica-io/iManCloudCore/client"
	"github.com/integrica-io/iManCloudCore/internal"
)

func GetCheckoutDetails(ctx context.Context, client *client.Client, libraryId string, docId string) (GetCheckoutDetailsOutput, error) {
	var data GetCheckoutDetailsOutput
	endpoint := client.BaseUrl.JoinPath("work", "api", "v2", "customers", client.TokenCfg.CustomerId, "libraries", libraryId, "documents", fmt.Sprintf("%s!%s", libraryId, docId), "checkout")

	req := internal.HttpRequestBuilder{}
	req.Context(ctx).Url(*endpoint).Method(internal.Get).ToJson(&data)

	if err := client.Req(req); err != nil {
		return data, err
	}
	return data, nil
}

type GetCheckoutDetailsOutput struct {
	Data struct {
		Alias               string    `json:"alias"`
		AppName             string    `json:"app_name"`
		Author              string    `json:"author"`
		CheckoutComment     string    `json:"checkout_comment"`
		CheckoutDate        time.Time `json:"checkout_date"`
		CheckoutDescription string    `json:"checkout_description"`
		CheckoutDueDate     time.Time `json:"checkout_due_date"`
		CheckoutLocation    string    `json:"checkout_location"`
		CheckoutPath        string    `json:"checkout_path"`
		CheckoutPortable    bool      `json:"checkout_portable"`
		Database            string    `json:"database"`
		DocumentNumber      int       `json:"document_number"`
		InUseBy             string    `json:"in_use_by"`
		InUseByDescription  string    `json:"in_use_by_description"`
		Version             int       `json:"version"`
		LockType            string    `json:"lock_type"`
	} `json:"data"`
}