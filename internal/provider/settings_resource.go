package provider

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/ap-1/terraform-provider-googlegroups/googlegroups"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &settingsResource{}
	_ resource.ResourceWithConfigure   = &settingsResource{}
	_ resource.ResourceWithImportState = &settingsResource{}
)

var (
	roles = map[string]int{
		"owners":       int(googlegroups.Owners),
		"managers":     int(googlegroups.Managers),
		"members":      int(googlegroups.Members),
		"organization": int(googlegroups.Organization),
		"anyone":       int(googlegroups.Anyone),
		"none":         int(googlegroups.NoRole),
	}
	joins = map[string]int{
		"anyone_can_ask":                       int(googlegroups.AnyoneCanAsk),
		"anyone_can_join":                      int(googlegroups.AnyoneCanJoin),
		"invited_only":                         int(googlegroups.InvitedOnly),
		"organization_can_ask":                 int(googlegroups.OrganizationCanAsk),
		"organization_can_join":                int(googlegroups.OrganizationCanJoin),
		"organization_can_join_anyone_can_ask": int(googlegroups.OrganizationCanJoinAnyoneCanAsk),
	}
	groupTypes = map[string]int{
		"discussion":          int(googlegroups.Discussion),
		"qa":                  int(googlegroups.QA),
		"collaborative_inbox": int(googlegroups.CollaborativeInbox),
	}
	moderations = map[string]int{
		"none":        int(googlegroups.NoModeration),
		"non_members": int(googlegroups.ModerateNonMembers),
		"all":         int(googlegroups.ModerateAllMessages),
	}
	newMembers = map[string]int{
		"cannot_post": int(googlegroups.NewMembersCannotPost),
		"can_post":    int(googlegroups.NewMembersCanPost),
		"moderated":   int(googlegroups.NewMembersModerated),
	}
	senders = map[string]int{
		"author": int(googlegroups.AuthorAddress),
		"group":  int(googlegroups.GroupAddress),
	}
	replyTos = map[string]int{
		"user_choice": int(googlegroups.ReplyToUserChoice),
		"author":      int(googlegroups.ReplyToAuthor),
		"owners":      int(googlegroups.ReplyToOwners),
		"group":       int(googlegroups.ReplyToGroup),
		"managers":    int(googlegroups.ReplyToManagers),
		"custom":      int(googlegroups.ReplyToCustom),
	}
	spams = map[string]int{
		"moderate_and_notify": int(googlegroups.ModerateAndNotify),
		"moderate_quietly":    int(googlegroups.ModerateQuietly),
		"allow":               int(googlegroups.AllowSpam),
		"reject":              int(googlegroups.RejectSpam),
	}
)

type field struct {
	name   string
	ptr    func(*googlegroups.Settings) any
	values map[string]int
}

func fields() []field {
	return []field{
		{"name", func(s *googlegroups.Settings) any { return &s.Name }, nil},
		{"description", func(s *googlegroups.Settings) any { return &s.Description }, nil},
		{"group_type", func(s *googlegroups.Settings) any { return &s.Type }, groupTypes},

		{"who_can_see_group", func(s *googlegroups.Settings) any { return &s.WhoCanSeeGroup }, roles},
		{"who_can_join", func(s *googlegroups.Settings) any { return &s.WhoCanJoin }, joins},
		{"who_can_view_conversations", func(s *googlegroups.Settings) any { return &s.WhoCanViewConversations }, roles},
		{"who_can_post", func(s *googlegroups.Settings) any { return &s.WhoCanPost }, roles},
		{"who_can_view_members", func(s *googlegroups.Settings) any { return &s.WhoCanViewMembers }, roles},
		{"who_can_manage_members", func(s *googlegroups.Settings) any { return &s.WhoCanManageMembers }, roles},
		{"who_can_modify_custom_roles", func(s *googlegroups.Settings) any { return &s.WhoCanModifyCustomRoles }, roles},
		{"who_can_modify_group_details", func(s *googlegroups.Settings) any { return &s.WhoCanModifyGroupDetails }, roles},
		{"who_can_contact_owners", func(s *googlegroups.Settings) any { return &s.WhoCanContactOwners }, roles},
		{"who_can_view_member_emails", func(s *googlegroups.Settings) any { return &s.WhoCanViewMemberEmails }, roles},
		{"who_can_reply_privately", func(s *googlegroups.Settings) any { return &s.WhoCanReplyPrivately }, roles},
		{"who_can_attach_files", func(s *googlegroups.Settings) any { return &s.WhoCanAttachFiles }, roles},
		{"who_can_moderate_content", func(s *googlegroups.Settings) any { return &s.WhoCanModerateContent }, roles},
		{"who_can_moderate_metadata", func(s *googlegroups.Settings) any { return &s.WhoCanModerateMetadata }, roles},
		{"who_can_post_as_group", func(s *googlegroups.Settings) any { return &s.WhoCanPostAsGroup }, roles},

		{"message_moderation", func(s *googlegroups.Settings) any { return &s.MessageModeration }, moderations},
		{"new_members", func(s *googlegroups.Settings) any { return &s.NewMembers }, newMembers},
		{"external_members", func(s *googlegroups.Settings) any { return &s.ExternalMembers }, nil},

		{"allow_email_posting", func(s *googlegroups.Settings) any { return &s.AllowEmailPosting }, nil},
		{"allow_web_posting", func(s *googlegroups.Settings) any { return &s.AllowWebPosting }, nil},
		{"conversation_history", func(s *googlegroups.Settings) any { return &s.ConversationHistory }, nil},
		{"conversation_mode", func(s *googlegroups.Settings) any { return &s.ConversationMode }, nil},

		{"default_sender", func(s *googlegroups.Settings) any { return &s.DefaultSender }, senders},
		{"subject_prefix", func(s *googlegroups.Settings) any { return &s.SubjectPrefix }, nil},
		{"reply_to", func(s *googlegroups.Settings) any { return &s.ReplyTo }, replyTos},
		{"custom_reply_to", func(s *googlegroups.Settings) any { return &s.CustomReplyTo }, nil},
		{"spam_handling", func(s *googlegroups.Settings) any { return &s.SpamHandling }, spams},
	}
}

type settingsResource struct {
	session *session
}

func NewSettingsResource() resource.Resource {
	return &settingsResource{}
}

func (r *settingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_settings"
}

func (r *settingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"group": schema.StringAttribute{
			MarkdownDescription: "Group address, such as `team@example.edu`.",
			Required:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
	}

	for _, f := range fields() {
		switch {
		case f.values != nil:
			attrs[f.name] = schema.StringAttribute{
				MarkdownDescription: "One of " + quoted(f.values) + ".",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf(slices.Sorted(maps.Keys(f.values))...)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}
		case isBool(f):
			attrs[f.name] = schema.BoolAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			}
		default:
			attrs[f.name] = schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			}
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Settings of a Google Group. Only the attributes set are managed, and destroying the resource leaves the group unchanged.",
		Attributes:          attrs,
	}
}

func (r *settingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.session = configuredSession(req.ProviderData, &resp.Diagnostics)
}

func (r *settingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	s, diags := r.apply(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(write(ctx, &resp.State, s)...)
}

func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	s, diags := r.apply(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(write(ctx, &resp.State, s)...)
}

func (r *settingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var group types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group"), &group)...)
	if resp.Diagnostics.HasError() {
		return
	}

	s, diags := r.settings(ctx, group.ValueString())
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(write(ctx, &resp.State, s)...)
}

func (r *settingsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (r *settingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group"), req.ID)...)
}

func (r *settingsResource) settings(ctx context.Context, group string) (*googlegroups.Settings, diag.Diagnostics) {
	var diags diag.Diagnostics

	client, err := r.session.groups(ctx)
	if err != nil {
		diags.AddError("Couldn't sign in to Google Groups", err.Error())
		return nil, diags
	}

	s, err := client.Settings(ctx, group)
	if err != nil {
		diags.AddError("Couldn't read settings of "+group, err.Error())
		return nil, diags
	}

	return s, diags
}

func (r *settingsResource) apply(ctx context.Context, plan tfsdk.Plan) (*googlegroups.Settings, diag.Diagnostics) {
	var group types.String
	diags := plan.GetAttribute(ctx, path.Root("group"), &group)
	if diags.HasError() {
		return nil, diags
	}

	s, readDiags := r.settings(ctx, group.ValueString())
	diags.Append(readDiags...)
	if diags.HasError() {
		return nil, diags
	}

	for _, f := range fields() {
		p := path.Root(f.name)

		if isBool(f) {
			var v types.Bool
			diags.Append(plan.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() && !v.IsUnknown() {
				*f.ptr(s).(*bool) = v.ValueBool()
			}

			continue
		}

		var v types.String
		diags.Append(plan.GetAttribute(ctx, p, &v)...)
		if v.IsNull() || v.IsUnknown() {
			continue
		}

		if f.values == nil {
			*f.ptr(s).(*string) = v.ValueString()
		} else {
			reflect.ValueOf(f.ptr(s)).Elem().SetInt(int64(f.values[v.ValueString()]))
		}
	}

	if diags.HasError() {
		return nil, diags
	}

	client, err := r.session.groups(ctx)
	if err != nil {
		diags.AddError("Couldn't sign in to Google Groups", err.Error())
		return nil, diags
	}

	if err := client.Update(ctx, s); err != nil {
		diags.AddError("Couldn't update settings of "+s.Address, err.Error())
		return nil, diags
	}

	return s, diags
}

func write(ctx context.Context, state *tfsdk.State, s *googlegroups.Settings) diag.Diagnostics {
	diags := state.SetAttribute(ctx, path.Root("group"), s.Address)

	for _, f := range fields() {
		if isBool(f) {
			diags.Append(state.SetAttribute(ctx, path.Root(f.name), *f.ptr(s).(*bool))...)
		} else {
			diags.Append(state.SetAttribute(ctx, path.Root(f.name), valueOf(f, s))...)
		}
	}

	return diags
}

func valueOf(f field, s *googlegroups.Settings) string {
	if f.values == nil {
		return *f.ptr(s).(*string)
	}

	n := int(reflect.ValueOf(f.ptr(s)).Elem().Int())
	for name, v := range f.values {
		if v == n {
			return name
		}
	}

	return fmt.Sprintf("unknown_%d", n)
}

func isBool(f field) bool {
	_, ok := f.ptr(&googlegroups.Settings{}).(*bool)

	return ok
}

func quoted(values map[string]int) string {
	names := slices.Sorted(maps.Keys(values))
	for i, n := range names {
		names[i] = "`" + n + "`"
	}

	return fmt.Sprint(names)
}
