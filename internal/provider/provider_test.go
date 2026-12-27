package provider

import (
	"context"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Limentin/iac/internal/gateway"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// run is a real gateway for one test, with a comment in its config that has to stay.
type run struct {
	folder string
	client *gateway.Client
}

func start(t *testing.T) *run {
	t.Helper()
	program := os.Getenv("LIMENTIN")
	if program == "" {
		t.Skip("LIMENTIN has to say where the program of the engine is")
	}
	// The path of a socket has to be short.
	folder, err := os.MkdirTemp("", "tf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	config := fmt.Sprintf("# Ours.\n[admin]\nsocket = %q\n", filepath.Join(folder, "admin.sock"))
	if err := os.WriteFile(filepath.Join(folder, "limentin.toml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(program, "run", filepath.Join(folder, "limentin.toml"))
	var output strings.Builder
	command.Stdout, command.Stderr = &output, &output
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})
	address := "unix:" + filepath.Join(folder, "admin.sock")
	client, err := gateway.New(gateway.Options{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("LIMENTIN_ADDRESS", address)
	for range 60 {
		if _, err = client.Program(t.Context()); err == nil {
			return &run{folder: folder, client: client}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("the gateway doesn't answer: %v\n%s", err, output.String())
	return nil
}

func (r *run) file(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(r.folder, "limentin.toml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// has checks what the file of the gateway holds after a step.
func (r *run) has(t *testing.T, wanted ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		text := r.file(t)
		for _, one := range wanted {
			if missing, ok := strings.CutPrefix(one, "not "); ok {
				if strings.Contains(text, missing) {
					return fmt.Errorf("%q should be gone from:\n%s", missing, text)
				}
			} else if !strings.Contains(text, one) {
				return fmt.Errorf("%q is missing in:\n%s", one, text)
			}
		}
		return nil
	}
}

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"limentin": func() (tfprotov6.ProviderServer, error) {
		limentin, err := New("test")
		if err != nil {
			return nil, err
		}
		return providerserver.NewProtocol6WithError(limentin)()
	},
}

func steps(t *testing.T, all ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: all})
}

const site = `
resource "limentin_pool" "web" {
  name    = "web"
  servers = ["127.0.0.1:18601", { address = "127.0.0.1:18602", weight = 2 }]
  health  = { path = "/health", interval_seconds = 5 }
}

resource "limentin_virtual_server" "shop" {
  name   = "shop"
  listen = "127.0.0.1:18600"
  hosts  = ["shop.example"]
  routes = [
    { path = "/", pool = limentin_pool.web.name },
    { path = "/old", rules = [{ redirect = "/new" }] },
  ]
}
`

func TestASiteIsMadeChangedAndRemoved(t *testing.T) {
	run := start(t)
	steps(t,
		resource.TestStep{
			Config: site,
			Check: run.has(t, "# Ours.", `name = "web"`, `weight = 2`, `hosts = ["shop.example"]`,
				`{ path = "/", pool = "web" }`),
		},
		// Nothing to do the second time.
		resource.TestStep{Config: site, PlanOnly: true},
		resource.TestStep{
			Config: strings.NewReplacer("weight = 2", "weight = 3", `"/health"`, `"/up"`).Replace(site),
			Check:  run.has(t, "weight = 3", `path = "/up"`),
		},
		resource.TestStep{
			Config: `resource "limentin_limits" "all" { connections = 1000 }`,
			Check:  run.has(t, "# Ours.", "[limits]", "connections = 1000", "not shop", "not web"),
		},
	)
	if err := run.has(t, "# Ours.", "not limits")(nil); err != nil {
		t.Error(err)
	}
}

func TestWhatSomebodyElseChangedIsPutRight(t *testing.T) {
	run := start(t)
	other := map[string]any{"servers": []any{"127.0.0.1:18609"}, "balance": "random"}
	steps(t,
		resource.TestStep{Config: site},
		resource.TestStep{
			PreConfig: func() {
				if _, err := run.client.Update(context.Background(), "pools", "web", other); err != nil {
					t.Fatal(err)
				}
			},
			Config: site,
			Check:  run.has(t, `"127.0.0.1:18601"`, "not 18609", "not random"),
		},
		resource.TestStep{
			PreConfig: func() {
				for _, part := range [][2]string{{"virtual_servers", "shop"}, {"pools", "web"}} {
					if _, err := run.client.Delete(context.Background(), part[0], part[1]); err != nil {
						t.Fatal(err)
					}
				}
			},
			Config: site,
			Check:  run.has(t, `name = "web"`, `name = "shop"`),
		},
	)
}

func TestAPartThatIsThereHasToBeImported(t *testing.T) {
	run := start(t)
	pool := map[string]any{"servers": []any{"127.0.0.1:18601"}}
	if _, err := run.client.Update(t.Context(), "pools", "web", pool); err != nil {
		t.Fatal(err)
	}
	config := `resource "limentin_pool" "web" {
		name    = "web"
		servers = ["127.0.0.1:18601"]
	}`
	steps(t,
		resource.TestStep{Config: config, ExpectError: regexp.MustCompile(`import limentin_pool`)},
		resource.TestStep{
			Config: config, ResourceName: "limentin_pool.web", ImportState: true, ImportStateId: "web",
			ImportStatePersist: true,
		},
		resource.TestStep{Config: config, PlanOnly: true},
	)
}

func TestAListenerForUDPHasANameOfItsOwn(t *testing.T) {
	run := start(t)
	config := site + `
		resource "limentin_stream" "game" {
			name     = "game"
			protocol = "udp"
			listen   = "127.0.0.1:18600"
			pool     = limentin_pool.web.name
		}
		# Options are for addresses where something listens already.
		resource "limentin_listener" "tcp" {
			address = limentin_virtual_server.shop.listen
			backlog = 100
		}
		resource "limentin_listener" "udp" {
			address  = limentin_stream.game.listen
			protocol = "udp"
		}`
	steps(t,
		resource.TestStep{Config: config, Check: run.has(t, `protocol = "udp"`, "backlog = 100")},
		resource.TestStep{
			ResourceName: "limentin_listener.udp", ImportState: true, ImportStateId: "udp:127.0.0.1:18600",
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if got := states[0].Attributes["protocol"]; got != "udp" {
					return fmt.Errorf("the protocol is %q", got)
				}
				return nil
			},
		},
	)
}

func TestListsAndTextsAreSettingsToo(t *testing.T) {
	run := start(t)
	config := `resource "limentin_trusted_proxies" "all" { value = ["10.0.0.0/8"] }`
	steps(t,
		resource.TestStep{Config: config, Check: run.has(t, `trusted_proxies = ["10.0.0.0/8"]`)},
		resource.TestStep{
			ResourceName: "limentin_trusted_proxies.all", ImportState: true,
			ImportStateId: "trusted_proxies", ImportStateCheck: func(all []*terraform.InstanceState) error {
				if got := all[0].Attributes["value.0"]; got != "10.0.0.0/8" {
					return fmt.Errorf("the value is %q", got)
				}
				return nil
			},
		},
	)
}

func TestMistakesShowInThePlan(t *testing.T) {
	start(t)
	steps(t,
		resource.TestStep{
			Config:      strings.Replace(site, "weight", "wieght", 1),
			ExpectError: regexp.MustCompile(`servers\[1\]: there is no option "wieght"`),
		},
		resource.TestStep{
			Config:      strings.Replace(site, "redirect", "redirekt", 1),
			ExpectError: regexp.MustCompile(`routes\[1\].rules\[0\]: there is no option\s+"redirekt"`),
		},
	)
}

func TestTheGatewaySaysWhatOnlyItCanKnow(t *testing.T) {
	start(t)
	steps(t, resource.TestStep{
		Config:      strings.Replace(site, "limentin_pool.web.name", `"wep"`, 1),
		ExpectError: regexp.MustCompile(`wep`),
	})
}

func TestTheStatusCanBeChecked(t *testing.T) {
	start(t)
	steps(t, resource.TestStep{
		Config: site + `
			data "limentin_status" "now" {
				depends_on = [limentin_virtual_server.shop]
			}`,
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("data.limentin_status.now", "pools.web.servers.#", "2"),
			resource.TestCheckResourceAttr("data.limentin_status.now",
				"virtual_servers.shop.listen.0", "127.0.0.1:18600"),
			resource.TestCheckResourceAttrSet("data.limentin_status.now", "config_version"),
		),
	})
}

func TestTheExamplesWork(t *testing.T) {
	files, err := filepath.Glob("../../examples/*/*.tf")
	if err != nil || len(files) < 5 {
		t.Fatalf("only %d examples: %v", len(files), err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			run := start(t)
			pool := map[string]any{"servers": []any{"127.0.0.1:18601"}}
			// Terraform asks again in each plan when a check needs it.
			isCheck := strings.Contains(file, "data-sources")
			if isCheck {
				if _, err := run.client.Update(t.Context(), "pools", "web", pool); err != nil {
					t.Fatal(err)
				}
			}
			steps(t, resource.TestStep{Config: read(t, file), ExpectNonEmptyPlan: isCheck})
		})
	}
	t.Run("provider.tf", func(t *testing.T) {
		start(t)
		// The first block says where the provider comes from. Here it is this one.
		_, config, _ := strings.Cut(read(t, "../../examples/provider.tf"), "\n}\n")
		steps(t, resource.TestStep{Config: config, PlanOnly: true, ExpectNonEmptyPlan: true})
	})
}

func read(t *testing.T, file string) string {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestAPrivateAuthorityHasToBeNamed(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(answer http.ResponseWriter, _ *http.Request) {
		_, _ = answer.Write([]byte(`{"program": "1.0.0"}`))
	}))
	defer server.Close()
	authority := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	for _, one := range []struct {
		authority []byte
		isTrusted bool
	}{{nil, false}, {authority, true}} {
		client, err := gateway.New(gateway.Options{Address: server.URL, Authority: one.authority})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Program(t.Context()); (err == nil) != one.isTrusted {
			t.Errorf("trusted: %v, %v", one.isTrusted, err)
		}
	}
}

func TestTheKeyGoesOnlyWhereItIsSafe(t *testing.T) {
	var key string
	server := httptest.NewServer(http.HandlerFunc(func(answer http.ResponseWriter, asked *http.Request) {
		key = asked.Header.Get("X-API-Key")
		if asked.URL.Path == "/config/pools/away" {
			http.Redirect(answer, asked, "/elsewhere", http.StatusFound)
			return
		}
		answer.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	client, err := gateway.New(gateway.Options{Address: server.URL, Key: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Read(t.Context(), "pools", "web"); key != "secret" || err == nil ||
		!strings.Contains(err.Error(), "no right") {
		t.Errorf("%q, %v", key, err)
	}
	if _, err := client.Read(t.Context(), "pools", "away"); err == nil {
		t.Error("another address should be an error")
	}
	_, err = gateway.New(gateway.Options{Address: "http://gateway.example.com/api", Key: "secret"})
	if err == nil {
		t.Error("the key would go over the network for everybody to read")
	}
}
