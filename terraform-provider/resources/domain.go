package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	linode "github.com/om20an00/cloudpilot/sdk"
)

var (
	_ resource.Resource                = (*DomainResource)(nil)
	_ resource.ResourceWithConfigure   = (*DomainResource)(nil)
	_ resource.ResourceWithImportState = (*DomainResource)(nil)
)

// NewDomainResource returns the cloudpilot_domain resource.
func NewDomainResource() resource.Resource { return &DomainResource{} }

// DomainResource manages a DNS zone.
type DomainResource struct{ client *linode.Client }

type domainModel struct {
	ID          types.String `tfsdk:"id"`
	Domain      types.String `tfsdk:"domain"`
	Type        types.String `tfsdk:"type"`
	SOAEmail    types.String `tfsdk:"soa_email"`
	Description types.String `tfsdk:"description"`
	Tags        types.Set    `tfsdk:"tags"`
	TTLSec      types.Int64  `tfsdk:"ttl_sec"`
	Status      types.String `tfsdk:"status"`
}

func (r *DomainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (r *DomainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DNS domain (zone). Changing `domain` or `type` replaces the zone.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The numeric domain ID.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain": schema.StringAttribute{
				Description:   "The domain name, for example `example.com`.",
				Required:      true,
				Validators:    []validator.String{domainValidator},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"type": schema.StringAttribute{
				Description:   "Zone type: `master` (default) or `slave`.",
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("master"),
				Validators:    []validator.String{oneOf("master", "slave")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"soa_email": schema.StringAttribute{
				Description: "SOA email address. Required for `master` zones.",
				Optional:    true,
				Validators:  []validator.String{emailValidator},
			},
			"description": schema.StringAttribute{
				Description: "A description of the domain.",
				Optional:    true,
			},
			"tags": schema.SetAttribute{
				Description: "Tags applied to the domain.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"ttl_sec": schema.Int64Attribute{
				Description:   "Default TTL in seconds (0 uses the provider default).",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"status": schema.StringAttribute{
				Description:   "Zone status, for example `active`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *DomainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (r *DomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan domainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tags, d := stringsFromSet(ctx, plan.Tags)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	dom, err := r.client.Domains.Create(ctx, &linode.CreateDomainRequest{
		Domain:      plan.Domain.ValueString(),
		Type:        plan.Type.ValueString(),
		SOAEmail:    plan.SOAEmail.ValueString(),
		Description: plan.Description.ValueString(),
		Tags:        tags,
		TTLSec:      int(plan.TTLSec.ValueInt64()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create domain", err.Error())
		return
	}
	resp.Diagnostics.Append(applyDomain(ctx, dom, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state domainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, ok := parseID(state.ID.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	dom, err := r.client.Domains.Get(ctx, id)
	if err != nil {
		if linode.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Unable to read domain", err.Error())
		return
	}
	resp.Diagnostics.Append(applyDomain(ctx, dom, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *DomainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state domainModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, ok := parseID(state.ID.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	tags, d := stringsFromSet(ctx, plan.Tags)
	resp.Diagnostics.Append(d...)
	if tags == nil {
		tags = []string{}
	}
	if resp.Diagnostics.HasError() {
		return
	}
	update := &linode.UpdateDomainRequest{
		Description: linode.String(plan.Description.ValueString()),
		Tags:        &tags,
	}
	if !plan.SOAEmail.IsNull() {
		update.SOAEmail = linode.String(plan.SOAEmail.ValueString())
	}
	if !plan.TTLSec.IsNull() && !plan.TTLSec.IsUnknown() {
		update.TTLSec = linode.Int(int(plan.TTLSec.ValueInt64()))
	}
	dom, err := r.client.Domains.Update(ctx, id, update)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update domain", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(applyDomain(ctx, dom, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state domainModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, ok := parseID(state.ID.ValueString(), &resp.Diagnostics)
	if !ok {
		return
	}
	if err := r.client.Domains.Delete(ctx, id); err != nil && !linode.IsNotFound(err) {
		resp.Diagnostics.AddError("Unable to delete domain", err.Error())
	}
}

func (r *DomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	passthroughNumericImport(ctx, req, resp)
}

func applyDomain(ctx context.Context, d *linode.Domain, m *domainModel) diag.Diagnostics {
	var diags diag.Diagnostics
	m.ID = types.StringValue(fmt.Sprint(d.ID))
	m.Domain = types.StringValue(d.Domain)
	m.Type = types.StringValue(d.Type)
	m.SOAEmail = stringOrNull(d.SOAEmail, m.SOAEmail)
	m.Description = stringOrNull(d.Description, m.Description)
	m.TTLSec = types.Int64Value(int64(d.TTLSec))
	m.Status = types.StringValue(d.Status)
	var td diag.Diagnostics
	m.Tags, td = setFromStrings(ctx, d.Tags, m.Tags)
	diags.Append(td...)
	return diags
}
