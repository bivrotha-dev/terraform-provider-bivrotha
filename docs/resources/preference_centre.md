---
page_title: "bivrotha_preference_centre Resource - bivrotha"
subcategory: ""
---

# bivrotha_preference_centre (Resource)

Branding of the org's hosted preference centre and the origins that may frame it. Destroy restores the default branding.
API: GET/PUT `/api/v1/consent/preference-centre`.

Import with the fixed id `preference_centre`.

## Example Usage

```terraform
resource "bivrotha_preference_centre" "this" {
  title           = "Your privacy choices"
  accent          = "#3355ff"
  theme           = "auto"
  frame_ancestors = ["https://www.example.com"]
}
```

## Schema

- `title`, `logo_url`, `accent`, `background`, `text` (String) Branding; colours as #rrggbb.
- `theme` (String) light, dark or auto. Default auto.
- `frame_ancestors` (List of String) https origins allowed to frame the page.
- `scoring_toggle` (Boolean) Show the 'do not score me' switch (preference `automated_decision_opt_out`) on the page. Unset keeps the stored value; the page shows it unless false.
