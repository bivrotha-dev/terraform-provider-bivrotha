package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newGroupBenchmarkResource() resource.Resource {
	return &docResource{
		typ:  "group_benchmark",
		desc: "A benchmark between the groups of one kind (MK-15): once a day the engine stores each cohort's quartiles and each group's percentile. A cohort under min_groups has no quartiles and no percentile.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Benchmark name (^[a-z][a-z0-9_]{0,63}$)."},
			{tf: "kind", api: "kind", required: true, desc: "The group kind ranked, for example store."},
			{tf: "metric", api: "metric", required: true, desc: "A group computed trait (unit group, group_kind equal to kind), or trait.<key> for a numeric group trait."},
			{tf: "cohort_by", api: "cohortBy", kind: kStrings, desc: "Up to three group trait keys whose values make the cohorts; none = one cohort of every group of the kind."},
			{tf: "min_groups", api: "minGroups", kind: kNumber, def: float64(20), desc: "The floor, 5-10000: a cohort with fewer groups has no quartiles and no percentile."},
			{tf: "epsilon", api: "epsilon", kind: kNumber, desc: "Unset: exact quartiles. A positive number adds noise to the quartiles and shows each group only its quartile band."},
			{tf: "higher_is_better", api: "higherIsBetter", kind: kBool, def: true, desc: "false: a lower value ranks higher."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "profiles/groups/benchmarks", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "profiles/groups/benchmarks", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "profiles/groups/benchmarks", q("name", sv(v, "name")), nil, nil)
		},
	}
}
