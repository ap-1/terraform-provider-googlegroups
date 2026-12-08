package provider

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/ap-1/terraform-provider-googlegroups/googlegroups"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &googleGroupsProvider{}

type googleGroupsProvider struct {
	version string
}

type providerModel struct {
	Exec *execModel `tfsdk:"exec"`
}

type execModel struct {
	Command types.String `tfsdk:"command"`
	Args    types.List   `tfsdk:"args"`
	Env     types.Map    `tfsdk:"env"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &googleGroupsProvider{version: version}
	}
}

func (p *googleGroupsProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "googlegroups"
	resp.Version = p.version
}

func (p *googleGroupsProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Google Groups settings through the Groups web app's API, signed in as a group manager.",
		Blocks: map[string]schema.Block{
			"exec": schema.SingleNestedBlock{
				MarkdownDescription: "Command that signs in to Google and prints the session's cookies to standard output in Netscape cookies.txt format. It runs once, the first time a resource needs Google Groups.",
				Validators:          []validator.Object{objectvalidator.IsRequired()},
				Attributes: map[string]schema.Attribute{
					"command": schema.StringAttribute{Required: true},
					"args":    schema.ListAttribute{ElementType: types.StringType, Optional: true},
					"env": schema.MapAttribute{
						MarkdownDescription: "Variables added to the provider's environment for the command.",
						ElementType:         types.StringType,
						Optional:            true,
						Sensitive:           true,
					},
				},
			},
		},
	}
}

func (p *googleGroupsProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var model providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	e := model.Exec
	for name, v := range map[string]interface{ IsUnknown() bool }{"command": e.Command, "args": e.Args, "env": e.Env} {
		if v.IsUnknown() {
			p := path.Root("exec").AtName(name)
			resp.Diagnostics.AddAttributeError(p, "Unknown "+p.String(), "The provider can't sign in until "+p.String()+" is known.")
		}
	}

	var args []string
	resp.Diagnostics.Append(e.Args.ElementsAs(ctx, &args, false)...)

	var env map[string]string
	resp.Diagnostics.Append(e.Env.ElementsAs(ctx, &env, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	s := &session{command: e.Command.ValueString(), args: args, env: os.Environ()}
	for k, v := range env {
		s.env = append(s.env, k+"="+v)
	}

	resp.ResourceData = s
}

func (p *googleGroupsProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewSettingsResource}
}

func (p *googleGroupsProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

type session struct {
	command string
	args    []string
	env     []string

	once   sync.Once
	client *googlegroups.Client
	err    error
}

func (s *session) groups(ctx context.Context) (*googlegroups.Client, error) {
	s.once.Do(func() {
		var stdout, stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, s.command, s.args...)
		cmd.Env, cmd.Stdout, cmd.Stderr = s.env, &stdout, &stderr

		if err := cmd.Run(); err != nil {
			s.err = fmt.Errorf("sign-in command: %w: %s", err, strings.TrimSpace(stderr.String()))
			return
		}

		jar, err := cookiejar.New(nil)
		if err != nil {
			s.err = err
			return
		}

		if err := loadCookiesTxt(jar, stdout.Bytes()); err != nil {
			s.err = fmt.Errorf("sign-in command output: %w", err)
			return
		}

		s.client = googlegroups.New(&http.Client{Transport: browserTransport{http.DefaultTransport}, Jar: jar})
	})

	return s.client, s.err
}

type browserTransport struct {
	rt http.RoundTripper
}

func (t browserTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0")

	return t.rt.RoundTrip(req)
}

func configuredSession(data any, diags *diag.Diagnostics) *session {
	if data == nil {
		return nil
	}

	s, ok := data.(*session)
	if !ok {
		diags.AddError("Unexpected provider data", fmt.Sprintf("Expected *session, got %T.", data))
	}

	return s
}
