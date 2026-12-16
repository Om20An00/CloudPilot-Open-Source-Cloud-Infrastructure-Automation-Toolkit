// Package resources contains the CloudPilot Terraform resources.
package resources

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	linode "github.com/om20an00/cloudpilot/sdk"
)

// clientFromProviderData extracts the SDK client handed over by the provider.
// ProviderData is nil while Terraform validates the config before configuring
// the provider, which is not an error.
func clientFromProviderData(data any, diags *diag.Diagnostics) *linode.Client {
	if data == nil {
		return nil
	}
	c, ok := data.(*linode.Client)
	if !ok {
		diags.AddError("Unexpected provider data type",
			fmt.Sprintf("Expected *linode.Client, got %T. This is a bug in the provider.", data))
		return nil
	}
	return c
}

func parseID(s string, diags *diag.Diagnostics) (int, bool) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		diags.AddError("Invalid ID", fmt.Sprintf("Resource ID %q is not a positive integer.", s))
		return 0, false
	}
	return id, true
}

// stringsFromSet converts a Terraform set of strings into a Go slice.
func stringsFromSet(ctx context.Context, s types.Set) ([]string, diag.Diagnostics) {
	if s.IsNull() || s.IsUnknown() {
		return nil, nil
	}
	var out []string
	diags := s.ElementsAs(ctx, &out, false)
	return out, diags
}

// setFromStrings converts API tags back into a set. An empty API value stays
// null when the configuration did not set the attribute, which avoids a
// spurious "inconsistent result after apply" for omitted optional attributes.
func setFromStrings(ctx context.Context, vals []string, prior types.Set) (types.Set, diag.Diagnostics) {
	if len(vals) == 0 && (prior.IsNull() || prior.IsUnknown()) {
		return types.SetNull(types.StringType), nil
	}
	if vals == nil {
		vals = []string{}
	}
	return types.SetValueFrom(ctx, types.StringType, vals)
}

// stringOrNull maps "" from the API to null when the prior value was null.
func stringOrNull(v string, prior types.String) types.String {
	if v == "" && (prior.IsNull() || prior.IsUnknown()) {
		return types.StringNull()
	}
	return types.StringValue(v)
}

// passthroughNumericImport validates that the import ID is a number.
func passthroughNumericImport(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) bool {
	if _, ok := parseID(req.ID, &resp.Diagnostics); !ok {
		return false
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	return !resp.Diagnostics.HasError()
}

// ---- validators ----

type regexValidator struct {
	re   *regexp.Regexp
	desc string
}

func matches(pattern, desc string) validator.String {
	return regexValidator{re: regexp.MustCompile(pattern), desc: desc}
}

func (v regexValidator) Description(context.Context) string         { return v.desc }
func (v regexValidator) MarkdownDescription(context.Context) string { return v.desc }
func (v regexValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !v.re.MatchString(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value",
			fmt.Sprintf("%s (got %q).", v.desc, req.ConfigValue.ValueString()))
	}
}

type oneOfValidator struct{ allowed []string }

func oneOf(allowed ...string) validator.String { return oneOfValidator{allowed: allowed} }

func (v oneOfValidator) Description(context.Context) string {
	return fmt.Sprintf("Value must be one of %v", v.allowed)
}
func (v oneOfValidator) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }
func (v oneOfValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for _, a := range v.allowed {
		if req.ConfigValue.ValueString() == a {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value",
		fmt.Sprintf("%s (got %q).", v.Description(ctx), req.ConfigValue.ValueString()))
}

var (
	labelValidator  = matches(`^[A-Za-z0-9][A-Za-z0-9._-]{1,62}[A-Za-z0-9]$`, "Label must be 3-64 characters: letters, digits, '.', '_' or '-', starting and ending with a letter or digit")
	tokenValidator  = matches(`^\S+$`, "Value must not be empty or contain whitespace")
	domainValidator = matches(`^([A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,}$`, "Value must be a valid domain name such as example.com")
	emailValidator  = matches(`^[^@\s]+@[^@\s]+\.[^@\s]+$`, "Value must be a valid email address")
)

var pathRootPass = path.Root("root_pass")
