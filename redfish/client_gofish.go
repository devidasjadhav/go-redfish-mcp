package redfish

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"strings"
	"time"

	gofish "github.com/stmcginnis/gofish"
	"github.com/stmcginnis/gofish/schemas"
)

// NewGofishClient creates a live Redfish client backed by the gofish library.
func NewGofishClient(cfg *ClientConfig) (Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("client config is required")
	}
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}

	authMode := "session"
	if cfg.BasicAuth {
		authMode = "basic"
	}

	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	gc := &gofishClient{
		cfg:      *cfg,
		base:     endpoint,
		authMode: authMode,
		tracker:  newStatusTracker(endpoint, authMode),
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: cfg.InsecureSkipVerify,
				},
			},
		},
	}

	if err := gc.connect(); err != nil {
		return nil, err
	}
	return gc, nil
}

type gofishClient struct {
	cfg        ClientConfig
	base       string
	authMode   string
	api        *gofish.APIClient
	httpClient *http.Client
	tracker    *statusTracker
}

func (g *gofishClient) svc() *gofish.Service {
	return g.api.GetService()
}

func (g *gofishClient) connect() error {
	config := gofish.ClientConfig{
		Endpoint:   g.base,
		Username:   g.cfg.Username,
		Password:   g.cfg.Password,
		Insecure:   g.cfg.InsecureSkipVerify,
		BasicAuth:  g.cfg.BasicAuth,
		HTTPClient: g.httpClient,
	}

	api, err := gofish.ConnectContext(context.Background(), config)
	if err != nil {
		return fmt.Errorf("gofish connect failed: %w", err)
	}
	g.api = api
	g.tracker.setConnected(true)
	return nil
}

func (g *gofishClient) ServiceRoot() (*ServiceRootData, error) {
	svc := g.svc()
	out := &ServiceRootData{
		ID: svc.ID, Name: svc.Name, Vendor: svc.Vendor,
		Product: svc.Product, RedfishVersion: svc.RedfishVersion, UUID: svc.UUID,
	}
	g.tracker.recordSuccess()
	return out, nil
}

func (g *gofishClient) Systems() ([]SystemSummary, error) {
	systems, err := g.svc().Systems()
	if err != nil {
		return nil, g.fail(err)
	}
	out := make([]SystemSummary, 0, len(systems))
	for _, s := range systems {
		out = append(out, SystemSummary{
			ID: s.ID, Name: s.Name, PowerState: string(s.PowerState),
			Health: gfHealth(s.Status), URI: s.ODataID,
		})
	}
	g.tracker.recordSuccess()
	return out, nil
}

func (g *gofishClient) GetSystem(id string) (*SystemDetail, error) {
	systems, err := g.svc().Systems()
	if err != nil {
		return nil, g.fail(err)
	}
	for _, s := range systems {
		if s.ID == id || s.ODataID == id || strings.HasSuffix(s.ODataID, "/"+id) {
			d := &SystemDetail{
				ID: s.ID, Name: s.Name, Manufacturer: s.Manufacturer, Model: s.Model,
				SerialNumber: s.SerialNumber, PowerState: string(s.PowerState),
				Health: gfHealth(s.Status), State: gfState(s.Status),
				HostName: s.HostName, IndicatorLED: string(s.IndicatorLED),
				URI: s.ODataID,
			}
			d.Boot = map[string]interface{}{
				"BootSourceOverrideTarget":  string(s.Boot.BootSourceOverrideTarget),
				"BootSourceOverrideEnabled": string(s.Boot.BootSourceOverrideEnabled),
			}
			g.tracker.recordSuccess()
			return d, nil
		}
	}
	return nil, g.fail(fmt.Errorf("system %q not found", id))
}

func (g *gofishClient) Managers() ([]ManagerSummary, error) {
	managers, err := g.svc().Managers()
	if err != nil {
		return nil, g.fail(err)
	}
	out := make([]ManagerSummary, 0, len(managers))
	for _, m := range managers {
		out = append(out, ManagerSummary{
			ID: m.ID, Name: m.Name, Type: string(m.ManagerType),
			Health: gfHealth(m.Status), URI: m.ODataID,
		})
	}
	g.tracker.recordSuccess()
	return out, nil
}

func (g *gofishClient) GetManager(id string) (*ManagerDetail, error) {
	managers, err := g.svc().Managers()
	if err != nil {
		return nil, g.fail(err)
	}
	for _, m := range managers {
		if m.ID == id || m.ODataID == id || strings.HasSuffix(m.ODataID, "/"+id) {
			d := &ManagerDetail{
				ID: m.ID, Name: m.Name, Type: string(m.ManagerType),
				Model: m.Model, FirmwareVersion: m.FirmwareVersion,
				Health: gfHealth(m.Status), State: gfState(m.Status),
				PowerState: string(m.PowerState), URI: m.ODataID,
			}
			g.tracker.recordSuccess()
			return d, nil
		}
	}
	return nil, g.fail(fmt.Errorf("manager %q not found", id))
}

func (g *gofishClient) Chassis() ([]ChassisSummary, error) {
	chassis, err := g.svc().Chassis()
	if err != nil {
		return nil, g.fail(err)
	}
	out := make([]ChassisSummary, 0, len(chassis))
	for _, c := range chassis {
		chType := ""
		if len(c.ChassisType) > 0 {
			chType = string(c.ChassisType[0])
		}
		out = append(out, ChassisSummary{
			ID: c.ID, Name: c.Name, Type: chType,
			Health: gfHealth(c.Status), URI: c.ODataID,
		})
	}
	g.tracker.recordSuccess()
	return out, nil
}

func (g *gofishClient) UpdateService() (*UpdateServiceData, error) {
	us, err := g.svc().UpdateService()
	if err != nil {
		return nil, g.fail(err)
	}
	out := &UpdateServiceData{
		ID: us.ID, Name: us.Name, ServiceEnabled: us.ServiceEnabled,
		MultipartSupported: us.MultipartHTTPPushURI != "",
		PushURI:            us.HTTPPushURI, MultipartPushURI: us.MultipartHTTPPushURI, URI: us.ODataID,
	}
	g.tracker.recordSuccess()
	return out, nil
}

func (g *gofishClient) FirmwareInventory() ([]InventoryItem, error) {
	return g.listSW(func() ([]*schemas.SoftwareInventory, error) {
		us, err := g.svc().UpdateService()
		if err != nil {
			return nil, err
		}
		return us.FirmwareInventory()
	})
}

func (g *gofishClient) SoftwareInventory() ([]InventoryItem, error) {
	return g.listSW(func() ([]*schemas.SoftwareInventory, error) {
		us, err := g.svc().UpdateService()
		if err != nil {
			return nil, err
		}
		return us.SoftwareInventory()
	})
}

func (g *gofishClient) listSW(fetch func() ([]*schemas.SoftwareInventory, error)) ([]InventoryItem, error) {
	items, err := fetch()
	if err != nil {
		return nil, g.fail(err)
	}
	out := make([]InventoryItem, 0, len(items))
	for _, item := range items {
		out = append(out, InventoryItem{
			ID: item.ID, Name: item.Name, Version: item.Version,
			Updateable: item.Updateable, Manufacturer: item.Manufacturer, URI: item.ODataID,
		})
	}
	g.tracker.recordSuccess()
	return out, nil
}

func (g *gofishClient) LogServices(parentType, parentID string) ([]LogServiceSummary, error) {
	return nil, fmt.Errorf("use direct HTTP client for log services")
}

func (g *gofishClient) LogEntries(parentType, parentID, logServiceID string, top, skip int) (*LogEntriesResult, error) {
	return nil, fmt.Errorf("use direct HTTP client for log entries")
}

func (g *gofishClient) GetTask(taskURI string) (*TaskData, error) {
	return nil, fmt.Errorf("use direct HTTP client for task operations")
}

func (g *gofishClient) GetTaskMonitor(monitorURI string) (*TaskMonitorResult, error) {
	return nil, fmt.Errorf("use direct HTTP client for task monitor")
}

func (g *gofishClient) ResetSystem(id string, resetType string) (*AsyncResult, error) {
	systems, err := g.svc().Systems()
	if err != nil {
		return nil, g.fail(err)
	}
	for _, s := range systems {
		if s.ID == id || strings.HasSuffix(s.ODataID, "/"+id) {
			taskInfo, err := s.Reset(schemas.ResetType(resetType))
			if err != nil {
				return nil, g.fail(err)
			}
			g.tracker.recordSuccess()
			return &AsyncResult{Accepted: true, Message: "reset submitted", InitialHTTPCode: 202, TaskMonitorURI: taskInfo.TaskMonitor}, nil
		}
	}
	return nil, g.fail(fmt.Errorf("system %q not found for reset", id))
}

func (g *gofishClient) ResetManager(id string, resetType string) (*AsyncResult, error) {
	managers, err := g.svc().Managers()
	if err != nil {
		return nil, g.fail(err)
	}
	for _, m := range managers {
		if m.ID == id || strings.HasSuffix(m.ODataID, "/"+id) {
			taskInfo, err := m.Reset(schemas.ResetType(resetType))
			if err != nil {
				return nil, g.fail(err)
			}
			g.tracker.recordSuccess()
			return &AsyncResult{Accepted: false, Message: "manager reset completed", InitialHTTPCode: 200, TaskMonitorURI: taskInfo.TaskMonitor}, nil
		}
	}
	return nil, g.fail(fmt.Errorf("manager %q not found for reset", id))
}

func (g *gofishClient) SetSystemBoot(id string, boot BootOverride, ifMatch string) error {
	return fmt.Errorf("use direct HTTP client for boot override")
}

func (g *gofishClient) SetLocationIndicator(resourceType, id string, active bool, ifMatch string) error {
	return fmt.Errorf("use direct HTTP client for location indicator")
}

func (g *gofishClient) SimpleUpdate(params SimpleUpdateParams) (*AsyncResult, error) {
	return nil, fmt.Errorf("use direct HTTP client for update operations")
}

func (g *gofishClient) MultipartHTTPPushUpdate(params MultipartPushParams) (*AsyncResult, error) {
	return nil, fmt.Errorf("use direct HTTP client for multipart push")
}

func (g *gofishClient) StartUpdate() (*AsyncResult, error) {
	return nil, fmt.Errorf("use direct HTTP client for start update")
}

func (g *gofishClient) Status() ClientStatus {
	return g.tracker.status()
}

func (g *gofishClient) Close() error {
	if g.api != nil {
		g.api.Logout()
		g.tracker.setConnected(false)
	}
	return nil
}

func (g *gofishClient) fail(err error) error {
	ne := CategorizeError(err)
	g.tracker.recordFailure(ne.Category, err)
	return err
}

func gfHealth(s schemas.Status) string { return string(s.Health) }
func gfState(s schemas.Status) string  { return string(s.State) }

// GofishAvailable indicates the gofish backend is compiled in.
const GofishAvailable = true
