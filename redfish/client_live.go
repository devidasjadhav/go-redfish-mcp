package redfish

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// NewClient creates a live Redfish client over HTTP.
func NewClient(cfg *ClientConfig) (Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("client config is required")
	}
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}
	if _, err := url.ParseRequestURI(endpoint); err != nil {
		return nil, fmt.Errorf("invalid endpoint %q: %w", endpoint, err)
	}

	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	hc := &http.Client{Timeout: timeout}
	authMode := "session"
	if cfg.BasicAuth {
		authMode = "basic"
	}
	if cfg.SessionToken != "" && cfg.SessionID != "" {
		authMode = "preexisting_session"
	}

	lc := &liveClient{
		cfg:     *cfg,
		http:    hc,
		base:    endpoint,
		mu:      sync.Mutex{},
		closed:  false,
		tracker: newStatusTracker(endpoint, authMode),
	}
	lc.tracker.setConnected(true)
	return lc, nil
}

type liveClient struct {
	cfg     ClientConfig
	http    *http.Client
	base    string
	mu      sync.Mutex
	closed  bool
	tracker *statusTracker
}

func (c *liveClient) ServiceRoot() (*ServiceRootData, error) {
	var data map[string]interface{}
	if err := c.getJSON("/redfish/v1", &data, nil); err != nil {
		return nil, err
	}
	root := &ServiceRootData{
		ID:               strVal(data, "Id"),
		Name:             strVal(data, "Name"),
		Vendor:           strVal(data, "Vendor"),
		Product:          strVal(data, "Product"),
		RedfishVersion:   strVal(data, "RedfishVersion"),
		UUID:             strVal(data, "UUID"),
		ProtocolFeatures: mapVal(data, "ProtocolFeaturesSupported"),
	}
	c.tracker.recordSuccess()
	return root, nil
}

func (c *liveClient) Systems() ([]SystemSummary, error) {
	return c.listSystemsLike("/redfish/v1/Systems")
}

func (c *liveClient) GetSystem(id string) (*SystemDetail, error) {
	uri := normalizeResourceURI(id, "/redfish/v1/Systems")
	var data map[string]interface{}
	h, err := c.getJSONWithHeaders(uri, &data)
	if err != nil {
		return nil, err
	}
	s := &SystemDetail{
		ID:               strVal(data, "Id"),
		Name:             strVal(data, "Name"),
		Manufacturer:     strVal(data, "Manufacturer"),
		Model:            strVal(data, "Model"),
		SerialNumber:     strVal(data, "SerialNumber"),
		PowerState:       strVal(data, "PowerState"),
		Health:           nestedStr(data, "Status", "Health"),
		State:            nestedStr(data, "Status", "State"),
		BIOSVersion:      strVal(data, "BiosVersion"),
		HostName:         strVal(data, "HostName"),
		IndicatorLED:     strVal(data, "IndicatorLED"),
		Boot:             mapVal(data, "Boot"),
		ProcessorSummary: mapVal(data, "ProcessorSummary"),
		MemorySummary:    mapVal(data, "MemorySummary"),
		ETag:             h.Get("ETag"),
		URI:              uri,
	}
	c.tracker.recordSuccess()
	return s, nil
}

func (c *liveClient) Managers() ([]ManagerSummary, error) {
	var coll map[string]interface{}
	if err := c.getJSON("/redfish/v1/Managers", &coll, nil); err != nil {
		return nil, err
	}
	members := memberURIs(coll)
	out := make([]ManagerSummary, 0, len(members))
	for _, uri := range members {
		var item map[string]interface{}
		if err := c.getJSON(uri, &item, nil); err != nil {
			return nil, err
		}
		out = append(out, ManagerSummary{ID: strVal(item, "Id"), Name: strVal(item, "Name"), Type: strVal(item, "ManagerType"), Health: nestedStr(item, "Status", "Health"), URI: uri})
	}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) GetManager(id string) (*ManagerDetail, error) {
	uri := normalizeResourceURI(id, "/redfish/v1/Managers")
	var data map[string]interface{}
	h, err := c.getJSONWithHeaders(uri, &data)
	if err != nil {
		return nil, err
	}
	m := &ManagerDetail{
		ID:              strVal(data, "Id"),
		Name:            strVal(data, "Name"),
		Type:            strVal(data, "ManagerType"),
		Model:           strVal(data, "Model"),
		FirmwareVersion: strVal(data, "FirmwareVersion"),
		Health:          nestedStr(data, "Status", "Health"),
		State:           nestedStr(data, "Status", "State"),
		PowerState:      strVal(data, "PowerState"),
		ETag:            h.Get("ETag"),
		URI:             uri,
	}
	c.tracker.recordSuccess()
	return m, nil
}

func (c *liveClient) Chassis() ([]ChassisSummary, error) {
	var coll map[string]interface{}
	if err := c.getJSON("/redfish/v1/Chassis", &coll, nil); err != nil {
		return nil, err
	}
	members := memberURIs(coll)
	out := make([]ChassisSummary, 0, len(members))
	for _, uri := range members {
		var item map[string]interface{}
		if err := c.getJSON(uri, &item, nil); err != nil {
			return nil, err
		}
		out = append(out, ChassisSummary{ID: strVal(item, "Id"), Name: strVal(item, "Name"), Type: strVal(item, "ChassisType"), Health: nestedStr(item, "Status", "Health"), URI: uri})
	}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) UpdateService() (*UpdateServiceData, error) {
	var data map[string]interface{}
	if err := c.getJSON("/redfish/v1/UpdateService", &data, nil); err != nil {
		return nil, err
	}
	us := &UpdateServiceData{
		ID:                         strVal(data, "Id"),
		Name:                       strVal(data, "Name"),
		ServiceEnabled:             boolVal(data, "ServiceEnabled"),
		MultipartSupported:         strVal(data, "MultipartHttpPushUri") != "",
		PushURI:                    strVal(data, "HttpPushUri"),
		MultipartPushURI:           strVal(data, "MultipartHttpPushUri"),
		SupportedTransferProtocols: stringSlice(data, "TransferProtocol@Redfish.AllowableValues"),
		URI:                        "/redfish/v1/UpdateService",
	}
	c.tracker.recordSuccess()
	return us, nil
}

func (c *liveClient) FirmwareInventory() ([]InventoryItem, error) {
	return c.listInventory("/redfish/v1/UpdateService/FirmwareInventory")
}

func (c *liveClient) SoftwareInventory() ([]InventoryItem, error) {
	return c.listInventory("/redfish/v1/UpdateService/SoftwareInventory")
}

func (c *liveClient) LogServices(parentType, parentID string) ([]LogServiceSummary, error) {
	uri := fmt.Sprintf("/redfish/v1/%s/%s/LogServices", normalizeResourcePlural(parentType), strings.TrimSpace(parentID))
	var coll map[string]interface{}
	if err := c.getJSON(uri, &coll, nil); err != nil {
		return nil, err
	}
	members := memberURIs(coll)
	out := make([]LogServiceSummary, 0, len(members))
	for _, m := range members {
		var item map[string]interface{}
		if err := c.getJSON(m, &item, nil); err != nil {
			return nil, err
		}
		out = append(out, LogServiceSummary{ID: strVal(item, "Id"), Name: strVal(item, "Name"), Enabled: boolVal(item, "ServiceEnabled"), URI: m})
	}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) LogEntries(parentType, parentID, logServiceID string, top, skip int) (*LogEntriesResult, error) {
	uri := fmt.Sprintf("/redfish/v1/%s/%s/LogServices/%s/Entries", normalizeResourcePlural(parentType), strings.TrimSpace(parentID), strings.TrimSpace(logServiceID))
	q := url.Values{}
	if top > 0 {
		q.Set("$top", fmt.Sprintf("%d", top))
	}
	if skip > 0 {
		q.Set("$skip", fmt.Sprintf("%d", skip))
	}
	if len(q) > 0 {
		uri += "?" + q.Encode()
	}
	var coll map[string]interface{}
	if err := c.getJSON(uri, &coll, nil); err != nil {
		return nil, err
	}
	entriesRaw, _ := coll["Members"].([]interface{})
	entries := make([]LogEntryData, 0, len(entriesRaw))
	for _, it := range entriesRaw {
		m, _ := it.(map[string]interface{})
		entries = append(entries, LogEntryData{ID: strVal(m, "Id"), Name: strVal(m, "Name"), Severity: strVal(m, "Severity"), Created: strVal(m, "Created"), Message: strVal(m, "Message"), MessageID: strVal(m, "MessageId"), EntryType: strVal(m, "EntryType")})
	}
	out := &LogEntriesResult{Entries: entries, TotalCount: intVal(coll, "Members@odata.count"), NextLink: strVal(coll, "Members@odata.nextLink")}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) GetTask(taskURI string) (*TaskData, error) {
	uri := normalizeResourceURI(taskURI, "/redfish/v1/TaskService/Tasks")
	var data map[string]interface{}
	if err := c.getJSON(uri, &data, nil); err != nil {
		return nil, err
	}
	out := &TaskData{ID: strVal(data, "Id"), Name: strVal(data, "Name"), TaskState: strVal(data, "TaskState"), TaskStatus: strVal(data, "TaskStatus"), StartTime: strVal(data, "StartTime"), EndTime: strVal(data, "EndTime"), PercentComplete: intVal(data, "PercentComplete"), URI: uri}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) GetTaskMonitor(monitorURI string) (*TaskMonitorResult, error) {
	var body map[string]interface{}
	headers, status, err := c.getJSONStatus(monitorURI, &body)
	if err != nil {
		return nil, err
	}
	out := &TaskMonitorResult{HTTPStatus: status, Complete: status >= 200 && status < 300 && status != 202, Headers: headerMap(headers), Body: body}
	if taskURI := strVal(body, "@odata.id"); taskURI != "" {
		task, _ := c.GetTask(taskURI)
		out.Task = task
	}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) ResetSystem(id string, resetType string) (*AsyncResult, error) {
	uri := normalizeResourceURI(id, "/redfish/v1/Systems")
	return c.postAction(uri, "#ComputerSystem.Reset", map[string]interface{}{"ResetType": resetType})
}

func (c *liveClient) ResetManager(id string, resetType string) (*AsyncResult, error) {
	uri := normalizeResourceURI(id, "/redfish/v1/Managers")
	return c.postAction(uri, "#Manager.Reset", map[string]interface{}{"ResetType": resetType})
}

func (c *liveClient) SetSystemBoot(id string, boot BootOverride, ifMatch string) error {
	uri := normalizeResourceURI(id, "/redfish/v1/Systems")
	body := map[string]interface{}{"Boot": map[string]interface{}{"BootSourceOverrideTarget": boot.Target}}
	if boot.Enabled != "" {
		body["Boot"].(map[string]interface{})["BootSourceOverrideEnabled"] = boot.Enabled
	}
	_, _, err := c.doJSON(http.MethodPatch, uri, body, headersWithIfMatch(ifMatch))
	if err != nil {
		return err
	}
	c.tracker.recordSuccess()
	return nil
}

func (c *liveClient) SetLocationIndicator(resourceType, id string, active bool, ifMatch string) error {
	uri := normalizeResourceURI(id, fmt.Sprintf("/redfish/v1/%s", normalizeResourcePlural(resourceType)))
	_, _, err := c.doJSON(http.MethodPatch, uri, map[string]interface{}{"LocationIndicatorActive": active}, headersWithIfMatch(ifMatch))
	if err != nil {
		return err
	}
	c.tracker.recordSuccess()
	return nil
}

func (c *liveClient) SimpleUpdate(params SimpleUpdateParams) (*AsyncResult, error) {
	body := map[string]interface{}{"ImageURI": params.ImageURI}
	if len(params.Targets) > 0 {
		body["Targets"] = params.Targets
	}
	if params.TransferProtocol != "" {
		body["TransferProtocol"] = params.TransferProtocol
	}
	if params.OperationApplyTime != "" {
		body["@Redfish.OperationApplyTime"] = params.OperationApplyTime
	}
	if params.ForceUpdate {
		body["ForceUpdate"] = true
	}
	return c.postAction("/redfish/v1/UpdateService", "#UpdateService.SimpleUpdate", body)
}

func (c *liveClient) MultipartHTTPPushUpdate(params MultipartPushParams) (*AsyncResult, error) {
	return nil, c.fail(fmt.Errorf("multipart HTTP push update is not implemented in live client"))
}

func (c *liveClient) StartUpdate() (*AsyncResult, error) {
	return c.postAction("/redfish/v1/UpdateService", "#UpdateService.StartUpdate", map[string]interface{}{})
}

func (c *liveClient) Status() ClientStatus {
	return c.tracker.status()
}

func (c *liveClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	c.tracker.setConnected(false)
	return nil
}

func (c *liveClient) listSystemsLike(uri string) ([]SystemSummary, error) {
	var coll map[string]interface{}
	if err := c.getJSON(uri, &coll, nil); err != nil {
		return nil, err
	}
	members := memberURIs(coll)
	out := make([]SystemSummary, 0, len(members))
	for _, m := range members {
		var item map[string]interface{}
		if err := c.getJSON(m, &item, nil); err != nil {
			return nil, err
		}
		out = append(out, SystemSummary{ID: strVal(item, "Id"), Name: strVal(item, "Name"), PowerState: strVal(item, "PowerState"), Health: nestedStr(item, "Status", "Health"), URI: m})
	}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) listInventory(uri string) ([]InventoryItem, error) {
	var coll map[string]interface{}
	if err := c.getJSON(uri, &coll, nil); err != nil {
		return nil, err
	}
	members := memberURIs(coll)
	out := make([]InventoryItem, 0, len(members))
	for _, m := range members {
		var item map[string]interface{}
		if err := c.getJSON(m, &item, nil); err != nil {
			return nil, err
		}
		out = append(out, InventoryItem{ID: strVal(item, "Id"), Name: strVal(item, "Name"), Version: strVal(item, "Version"), Updateable: boolVal(item, "Updateable"), Manufacturer: strVal(item, "Manufacturer"), URI: m})
	}
	c.tracker.recordSuccess()
	return out, nil
}

func (c *liveClient) postAction(resourceURI, actionName string, payload map[string]interface{}) (*AsyncResult, error) {
	var resource map[string]interface{}
	if err := c.getJSON(resourceURI, &resource, nil); err != nil {
		return nil, err
	}
	actions := mapVal(resource, "Actions")
	action := mapVal(actions, actionName)
	target := strVal(action, "target")
	if target == "" {
		return nil, c.fail(fmt.Errorf("action target %s not found on %s", actionName, resourceURI))
	}
	if payload == nil {
		payload = map[string]interface{}{}
	}
	headers, status, err := c.doJSON(http.MethodPost, target, payload, nil)
	if err != nil {
		return nil, err
	}
	result := &AsyncResult{Accepted: status == http.StatusAccepted, InitialHTTPCode: status, Message: "action submitted"}
	if status == http.StatusAccepted {
		result.TaskMonitorURI = headers.Get("Location")
		result.TaskURI = headers.Get("Location")
		result.Message = "accepted"
	}
	c.tracker.recordSuccess()
	return result, nil
}

func (c *liveClient) getJSON(path string, out interface{}, headers map[string]string) error {
	_, status, body, err := c.do(http.MethodGet, path, nil, headersInto(headers))
	if err != nil {
		return c.fail(err)
	}
	if status < 200 || status >= 300 {
		return c.fail(fmt.Errorf("http %d: %s", status, string(body)))
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return c.fail(err)
		}
	}
	return nil
}

func (c *liveClient) getJSONWithHeaders(path string, out interface{}) (http.Header, error) {
	headers, status, body, err := c.do(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, c.fail(err)
	}
	if status < 200 || status >= 300 {
		return nil, c.fail(fmt.Errorf("http %d: %s", status, string(body)))
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return nil, c.fail(err)
		}
	}
	return headers, nil
}

func (c *liveClient) getJSONStatus(path string, out interface{}) (http.Header, int, error) {
	headers, status, body, err := c.do(http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, 0, c.fail(err)
	}
	if status < 200 || status >= 300 {
		return nil, status, c.fail(fmt.Errorf("http %d: %s", status, string(body)))
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return nil, status, c.fail(err)
		}
	}
	return headers, status, nil
}

func (c *liveClient) doJSON(method, path string, payload interface{}, headers map[string]string) (http.Header, int, error) {
	body, err := json.Marshal(payload)
	if payload == nil {
		body = nil
		err = nil
	}
	if err != nil {
		return nil, 0, c.fail(err)
	}
	resHeaders, status, resBody, err := c.do(method, path, body, headers)
	if err != nil {
		return nil, 0, c.fail(err)
	}
	if status < 200 || status >= 300 {
		return nil, status, c.fail(fmt.Errorf("http %d: %s", status, string(resBody)))
	}
	return resHeaders, status, nil
}

func (c *liveClient) do(method, path string, body []byte, headers map[string]string) (http.Header, int, []byte, error) {
	uri := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		uri = c.base + path
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, uri, reader)
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("OData-Version", "4.0")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.BasicAuth {
		req.SetBasicAuth(c.cfg.Username, c.cfg.Password)
	} else if c.cfg.SessionToken != "" {
		req.Header.Set("X-Auth-Token", c.cfg.SessionToken)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, nil, err
	}
	return resp.Header, resp.StatusCode, respBody, nil
}

func (c *liveClient) fail(err error) error {
	ne := CategorizeError(err)
	c.tracker.recordFailure(ne.Category, err)
	return err
}

func normalizeResourceURI(v, prefix string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "/") || strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
		return v
	}
	return strings.TrimRight(prefix, "/") + "/" + v
}

func memberURIs(data map[string]interface{}) []string {
	raw, _ := data["Members"].([]interface{})
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		m, _ := item.(map[string]interface{})
		if uri := strVal(m, "@odata.id"); uri != "" {
			out = append(out, uri)
		}
	}
	return out
}

func strVal(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func intVal(m map[string]interface{}, key string) int {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	default:
		return 0
	}
}

func boolVal(m map[string]interface{}, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func mapVal(m map[string]interface{}, key string) map[string]interface{} {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	out, _ := v.(map[string]interface{})
	return out
}

func nestedStr(m map[string]interface{}, parent, key string) string {
	p := mapVal(m, parent)
	if p == nil {
		return ""
	}
	return strVal(p, key)
}

func stringSlice(m map[string]interface{}, key string) []string {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	raw, _ := v.([]interface{})
	out := make([]string, 0, len(raw))
	for _, it := range raw {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func headersWithIfMatch(ifMatch string) map[string]string {
	if strings.TrimSpace(ifMatch) == "" {
		return nil
	}
	return map[string]string{"If-Match": ifMatch}
}

func headerMap(h http.Header) map[string]string {
	out := map[string]string{}
	for k, vals := range h {
		if len(vals) > 0 {
			out[k] = vals[0]
		}
	}
	return out
}

func headersInto(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
