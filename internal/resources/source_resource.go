// internal/resources/source_resource.go
package resources

import (
    "context"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
    "github.com/jemanuels/terraform-provider-sailpoint-isc/internal/client"
)

type SourceResource struct{ client *client.ISCClient }

type SourceModel struct {
    ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Type        types.String `tfsdk:"type"`
	ConnectorID types.String `tfsdk:"connector_id"`
	ClusterID   types.String `tfsdk:"cluster_id"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

type sourcePayload struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Type        string            `json:"type"`
	Connector   string            `json:"connector"`
	Cluster     map[string]string `json:"cluster"`
}

type sourceAPIResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Connector   string `json:"connector"`
	Cluster     struct {
		ID string `json:"id"`
	} `json:"cluster"`
}

func NewSourceResource() resource.Resource { return &SourceResource{} }

func (r *SourceResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
    if req.ProviderData != nil {
        r.client = req.ProviderData.(*client.ISCClient)
    }
	c, ok := req.ProviderData.(*client.ISCClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Provider Data", fmt.Sprintf("Expected *client.ISCClient, got: %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *SourceResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = "sailpoint-isc_source"
}

func (r *SourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = schema.Schema{
		Description: "Manages a SailPoint ISC Source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier assigned by ISC.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Display name of the source.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Human-readable description.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Source type e.g. 'Active Directory - Direct'.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(), // type is immutable in ISC
				},
			},
			"connector_id": schema.StringAttribute{
				Required:    true,
				Description: "Connector ID e.g. 'active-directory'.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"cluster_id": schema.StringAttribute{
				Required:    true,
				Description: "Virtual Appliance cluster ID to attach the source to.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the source is active.",
			},
		},
	}
}

func (r *SourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    var plan SourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := sourcePayload{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
		Type:        plan.Type.ValueString(),
		Connector:   plan.ConnectorID.ValueString(),
		Cluster:     map[string]string{"id": plan.ClusterID.ValueString()},
	}

	var result sourceAPIResponse
	if err := r.client.Post(ctx, "/sources", payload, &result); err != nil {
		resp.Diagnostics.AddError("Error Creating Source", err.Error())
		return
	}

	mapResponseToModel(&result, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *SourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
   var state SourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var result sourceAPIResponse
	err := r.client.Get(ctx, "/sources/"+state.ID.ValueString(), &result)
	if err != nil {
		var nfe *client.NotFoundError
		if errors.As(err, &nfe) {
			resp.State.RemoveResource(ctx) // Drift detection — resource deleted outside TF
			return
		}
		resp.Diagnostics.AddError("Error Reading Source", err.Error())
		return
	}

	mapResponseToModel(&result, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *SourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    var plan SourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ISC uses JSON Patch for source updates (RFC 6902)
	patch := []map[string]interface{}{
		{"op": "replace", "path": "/name", "value": plan.Name.ValueString()},
		{"op": "replace", "path": "/description", "value": plan.Description.ValueString()},
		{"op": "replace", "path": "/cluster/id", "value": plan.ClusterID.ValueString()},
	}

	var result sourceAPIResponse
	if err := r.client.Patch(ctx, "/sources/"+plan.ID.ValueString(), patch, &result); err != nil {
		resp.Diagnostics.AddError("Error Updating Source", err.Error())
		return
	}

	mapResponseToModel(&result, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *SourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var state SourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.Delete(ctx, "/sources/"+state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error Deleting Source", err.Error())
	}
}

func (r *SourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// terraform import sailpoint-isc_source.example <source_id>
	var state SourceModel
	state.ID = types.StringValue(req.ID)

	var result sourceAPIResponse
	if err := r.client.Get(ctx, "/sources/"+req.ID, &result); err != nil {
		resp.Diagnostics.AddError("Error Importing Source", err.Error())
		return
	}

	mapResponseToModel(&result, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Helper -----------------------------------------------------------------------

func mapResponseToModel(src *sourceAPIResponse, m *SourceModel) {
	m.ID          = types.StringValue(src.ID)
	m.Name        = types.StringValue(src.Name)
	m.Description = types.StringValue(src.Description)
	m.Type        = types.StringValue(src.Type)
	m.ConnectorID = types.StringValue(src.Connector)
	m.ClusterID   = types.StringValue(src.Cluster.ID)
}