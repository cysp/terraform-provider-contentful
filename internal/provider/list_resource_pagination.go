package provider

import (
	"context"
	"iter"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
)

func paginateContentfulCollectionItemsAsListResults[Item any](
	ctx context.Context,
	req list.ListRequest,
	fetchPage func(ctx context.Context, skip, limit int64) (contentfulCollection[Item], diag.Diagnostics),
	buildResult func(item Item) list.ListResult,
) iter.Seq[list.ListResult] {
	return func(yield func(list.ListResult) bool) {
		var skip int64

		for {
			limit := defaultPageLimit
			if req.Limit > 0 {
				limit = min(limit, req.Limit-skip)
			}

			collection, diagnostics := fetchPage(ctx, skip, limit)
			if diagnostics.HasError() {
				yield(list.ListResult{Diagnostics: diagnostics})

				return
			}

			items := collection.GetItems()
			for _, item := range items {
				if !yield(buildResult(item)) {
					return
				}

				skip++
				if req.Limit > 0 && skip >= req.Limit {
					return
				}
			}

			if total, ok := collection.GetTotal().Get(); len(items) == 0 || (ok && skip >= int64(total)) {
				return
			}
		}
	}
}
