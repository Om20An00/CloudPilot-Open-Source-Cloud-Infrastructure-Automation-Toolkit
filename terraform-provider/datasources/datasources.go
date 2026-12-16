// Package datasources contains the CloudPilot Terraform data sources.
package datasources

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	linode "github.com/om20an00/cloudpilot/sdk"
)

func clientFromProviderData(data any, diags *diag.Diagnostics) *linode.Client {
	if data == nil {
		return nil
	}
	c, ok := data.(*linode.Client)
	if !ok {
		diags.AddError("Unexpected provider data type", fmt.Sprintf("Expected *linode.Client, got %T.", data))
		return nil
	}
	return c
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// instanceItem is the shape shared by the instance and instances data sources.
type instanceItem struct {
	ID     types.String `tfsdk:"id"`
	Label  types.String `tfsdk:"label"`
	Region types.String `tfsdk:"region"`
	Type   types.String `tfsdk:"type"`
	Image  types.String `tfsdk:"image"`
	Status types.String `tfsdk:"status"`
	IPv4   []string     `tfsdk:"ipv4"`
	IPv6   types.String `tfsdk:"ipv6"`
	Tags   []string     `tfsdk:"tags"`
}

func toItem(i linode.Instance) instanceItem {
	return instanceItem{
		ID:     types.StringValue(strconv.Itoa(i.ID)),
		Label:  types.StringValue(i.Label),
		Region: types.StringValue(i.Region),
		Type:   types.StringValue(i.Type),
		Image:  types.StringValue(i.Image),
		Status: types.StringValue(i.Status),
		IPv4:   nonNil(i.IPv4),
		IPv6:   types.StringValue(i.IPv6),
		Tags:   nonNil(i.Tags),
	}
}

func computedString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Description: desc, Computed: true}
}

func computedStrings(desc string) schema.ListAttribute {
	return schema.ListAttribute{Description: desc, Computed: true, ElementType: types.StringType}
}

func instanceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"label":  computedString("Instance label."),
		"region": computedString("Region ID."),
		"type":   computedString("Plan type."),
		"image":  computedString("Image the instance was deployed from."),
		"status": computedString("Current status."),
		"ipv4":   computedStrings("Public IPv4 addresses."),
		"ipv6":   computedString("IPv6 address."),
		"tags":   computedStrings("Tags."),
	}
}

// ---- cloudpilot_instance ----

var _ datasource.DataSourceWithConfigure = (*InstanceDataSource)(nil)

// NewInstanceDataSource returns the cloudpilot_instance data source.
func NewInstanceDataSource() datasource.DataSource { return &InstanceDataSource{} }

// InstanceDataSource looks up one instance by ID.
type InstanceDataSource struct{ client *linode.Client }

func (d *InstanceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance"
}

func (d *InstanceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := instanceAttributes()
	attrs["id"] = schema.StringAttribute{Description: "The numeric instance ID to look up.", Required: true}
	resp.Schema = schema.Schema{Description: "Looks up a compute instance by ID.", Attributes: attrs}
}

func (d *InstanceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (d *InstanceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg instanceItem
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := strconv.Atoi(cfg.ID.ValueString())
	if err != nil || id <= 0 {
		resp.Diagnostics.AddAttributeError(pathID, "Invalid instance ID", fmt.Sprintf("%q is not a positive integer.", cfg.ID.ValueString()))
		return
	}
	inst, err := d.client.Instances.Get(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read instance", err.Error())
		return
	}
	item := toItem(*inst)
	resp.Diagnostics.Append(resp.State.Set(ctx, &item)...)
}

// ---- cloudpilot_instances ----

var _ datasource.DataSourceWithConfigure = (*InstancesDataSource)(nil)

// NewInstancesDataSource returns the cloudpilot_instances data source.
func NewInstancesDataSource() datasource.DataSource { return &InstancesDataSource{} }

// InstancesDataSource lists instances, optionally filtered by region and tag.
type InstancesDataSource struct{ client *linode.Client }

type instancesModel struct {
	ID        types.String   `tfsdk:"id"`
	Region    types.String   `tfsdk:"region"`
	Tag       types.String   `tfsdk:"tag"`
	Instances []instanceItem `tfsdk:"instances"`
}

func (d *InstancesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instances"
}

func (d *InstancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	nested := instanceAttributes()
	nested["id"] = computedString("Instance ID.")
	resp.Schema = schema.Schema{
		Description: "Lists compute instances, optionally filtered by region and/or tag.",
		Attributes: map[string]schema.Attribute{
			"id":     schema.StringAttribute{Description: "Placeholder identifier.", Computed: true},
			"region": schema.StringAttribute{Description: "Only return instances in this region.", Optional: true},
			"tag":    schema.StringAttribute{Description: "Only return instances with this tag.", Optional: true},
			"instances": schema.ListNestedAttribute{
				Description:  "The matching instances.",
				Computed:     true,
				NestedObject: schema.NestedAttributeObject{Attributes: nested},
			},
		},
	}
}

func (d *InstancesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (d *InstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg instancesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	all, err := d.client.Instances.ListAll(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to list instances", err.Error())
		return
	}
	items := []instanceItem{}
	for _, inst := range all {
		if !cfg.Region.IsNull() && inst.Region != cfg.Region.ValueString() {
			continue
		}
		if !cfg.Tag.IsNull() && !contains(inst.Tags, cfg.Tag.ValueString()) {
			continue
		}
		items = append(items, toItem(inst))
	}
	cfg.ID = types.StringValue("instances")
	cfg.Instances = items
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// ---- cloudpilot_domain ----

var _ datasource.DataSourceWithConfigure = (*DomainDataSource)(nil)

// NewDomainDataSource returns the cloudpilot_domain data source.
func NewDomainDataSource() datasource.DataSource { return &DomainDataSource{} }

// DomainDataSource looks up a domain by name.
type DomainDataSource struct{ client *linode.Client }

type domainDSModel struct {
	ID          types.String `tfsdk:"id"`
	Domain      types.String `tfsdk:"domain"`
	Type        types.String `tfsdk:"type"`
	SOAEmail    types.String `tfsdk:"soa_email"`
	Description types.String `tfsdk:"description"`
	Status      types.String `tfsdk:"status"`
	TTLSec      types.Int64  `tfsdk:"ttl_sec"`
	Tags        []string     `tfsdk:"tags"`
}

func (d *DomainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (d *DomainDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Looks up a DNS domain by name.",
		Attributes: map[string]schema.Attribute{
			"domain":      schema.StringAttribute{Description: "The domain name to look up.", Required: true},
			"id":          computedString("Domain ID."),
			"type":        computedString("Zone type."),
			"soa_email":   computedString("SOA email."),
			"description": computedString("Description."),
			"status":      computedString("Status."),
			"ttl_sec":     schema.Int64Attribute{Description: "Default TTL in seconds.", Computed: true},
			"tags":        computedStrings("Tags."),
		},
	}
}

func (d *DomainDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (d *DomainDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg domainDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dom, err := d.client.Domains.FindByName(ctx, cfg.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to list domains", err.Error())
		return
	}
	if dom == nil {
		resp.Diagnostics.AddError("Domain not found", fmt.Sprintf("No domain named %q exists in this account.", cfg.Domain.ValueString()))
		return
	}
	out := domainDSModel{
		ID: types.StringValue(strconv.Itoa(dom.ID)), Domain: types.StringValue(dom.Domain),
		Type: types.StringValue(dom.Type), SOAEmail: types.StringValue(dom.SOAEmail),
		Description: types.StringValue(dom.Description), Status: types.StringValue(dom.Status),
		TTLSec: types.Int64Value(int64(dom.TTLSec)), Tags: nonNil(dom.Tags),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

var pathID = path.Root("id")
