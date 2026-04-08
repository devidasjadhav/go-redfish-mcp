package redfish

import (
	"fmt"
	"strings"
	"time"
)

// MockClient implements Client with in-memory fixtures for testing.
type MockClient struct {
	tracker *statusTracker
}

// NewMockClient creates a mock Redfish client with hardcoded fixtures.
func NewMockClient() *MockClient {
	return &MockClient{
		tracker: newStatusTracker("https://mock-bmc.local", "session"),
	}
}

func (m *MockClient) ServiceRoot() (*ServiceRootData, error) {
	m.tracker.recordSuccess()
	return &ServiceRootData{
		ID:             "RootService",
		Name:           "Root Service",
		Vendor:         "MockVendor",
		Product:        "MockBMC",
		RedfishVersion: "1.23.1",
		UUID:           "00000000-0000-0000-0000-000000000001",
		ProtocolFeatures: map[string]interface{}{
			"ExpandQuery": map[string]interface{}{"ExpandAll": true},
			"FilterQuery": true,
		},
	}, nil
}

func (m *MockClient) Systems() ([]SystemSummary, error) {
	m.tracker.recordSuccess()
	return []SystemSummary{
		{ID: "System.1", Name: "Server 1", PowerState: "On", Health: "OK", URI: "/redfish/v1/Systems/System.1"},
		{ID: "System.2", Name: "Server 2", PowerState: "Off", Health: "Warning", URI: "/redfish/v1/Systems/System.2"},
	}, nil
}

func (m *MockClient) GetSystem(id string) (*SystemDetail, error) {
	systems := map[string]*SystemDetail{
		"System.1": {
			ID: "System.1", Name: "Server 1", Manufacturer: "MockVendor", Model: "PowerEdge Mock",
			SerialNumber: "SN00001", PowerState: "On", Health: "OK", State: "Enabled",
			BIOSVersion: "2.1.0", HostName: "host1",
			Boot: map[string]interface{}{
				"BootSourceOverrideTarget":  "None",
				"BootSourceOverrideEnabled": "Disabled",
			},
			ProcessorSummary: map[string]interface{}{"Count": 2, "Model": "Intel Xeon"},
			MemorySummary:    map[string]interface{}{"TotalSystemMemoryGiB": 128},
			ETag:             "W/\"12345\"",
			URI:              "/redfish/v1/Systems/System.1",
			AllowedResets:    []string{"On", "ForceOff", "GracefulShutdown", "ForceRestart", "Nmi"},
		},
		"System.2": {
			ID: "System.2", Name: "Server 2", Manufacturer: "MockVendor", Model: "PowerEdge Mock",
			SerialNumber: "SN00002", PowerState: "Off", Health: "Warning", State: "Enabled",
			BIOSVersion: "2.0.5",
			ETag:        "W/\"12346\"",
			URI:         "/redfish/v1/Systems/System.2",
			AllowedResets: []string{"On", "ForceOff", "ForceRestart"},
		},
	}

	sys, ok := systems[id]
	if !ok {
		err := fmt.Errorf("system %q not found: 404", id)
		m.tracker.recordFailure(ErrCatNotFound, err)
		return nil, err
	}
	m.tracker.recordSuccess()
	return sys, nil
}

func (m *MockClient) Managers() ([]ManagerSummary, error) {
	m.tracker.recordSuccess()
	return []ManagerSummary{
		{ID: "BMC.1", Name: "Manager 1", Type: "BMC", Health: "OK", URI: "/redfish/v1/Managers/BMC.1"},
	}, nil
}

func (m *MockClient) GetManager(id string) (*ManagerDetail, error) {
	if id != "BMC.1" {
		err := fmt.Errorf("manager %q not found: 404", id)
		m.tracker.recordFailure(ErrCatNotFound, err)
		return nil, err
	}
	m.tracker.recordSuccess()
	return &ManagerDetail{
		ID: "BMC.1", Name: "Manager 1", Type: "BMC", Model: "iDRAC Mock",
		FirmwareVersion: "6.10.00.00", Health: "OK", State: "Enabled", PowerState: "On",
		ETag: "W/\"mgr-1\"", URI: "/redfish/v1/Managers/BMC.1",
		AllowedResets: []string{"GracefulRestart", "ForceRestart"},
	}, nil
}

func (m *MockClient) Chassis() ([]ChassisSummary, error) {
	m.tracker.recordSuccess()
	return []ChassisSummary{
		{ID: "Chassis.1", Name: "Main Chassis", Type: "RackMount", Health: "OK", URI: "/redfish/v1/Chassis/Chassis.1"},
	}, nil
}

func (m *MockClient) UpdateService() (*UpdateServiceData, error) {
	m.tracker.recordSuccess()
	return &UpdateServiceData{
		ID: "UpdateService", Name: "Update Service", ServiceEnabled: true,
		MultipartSupported: true,
		PushURI:            "/redfish/v1/UpdateService/FWUpdate",
		MultipartPushURI:   "/redfish/v1/UpdateService/MultipartUpload",
		SupportedTransferProtocols: []string{"HTTP", "HTTPS", "TFTP"},
		URI: "/redfish/v1/UpdateService",
	}, nil
}

func (m *MockClient) FirmwareInventory() ([]InventoryItem, error) {
	m.tracker.recordSuccess()
	return []InventoryItem{
		{ID: "FW-BIOS", Name: "BIOS", Version: "2.1.0", Updateable: true, Manufacturer: "MockVendor", URI: "/redfish/v1/UpdateService/FirmwareInventory/FW-BIOS"},
		{ID: "FW-BMC", Name: "BMC Firmware", Version: "6.10.00.00", Updateable: true, Manufacturer: "MockVendor", URI: "/redfish/v1/UpdateService/FirmwareInventory/FW-BMC"},
	}, nil
}

func (m *MockClient) SoftwareInventory() ([]InventoryItem, error) {
	m.tracker.recordSuccess()
	return []InventoryItem{
		{ID: "SW-OS", Name: "OS Collector", Version: "1.2.3", Updateable: false, URI: "/redfish/v1/UpdateService/SoftwareInventory/SW-OS"},
	}, nil
}

func (m *MockClient) LogServices(parentType, parentID string) ([]LogServiceSummary, error) {
	m.tracker.recordSuccess()
	return []LogServiceSummary{
		{ID: "SEL", Name: "System Event Log", Enabled: true, EntryCount: 3, URI: fmt.Sprintf("/redfish/v1/%s/%s/LogServices/SEL", capitalizeParentType(parentType), parentID)},
	}, nil
}

func (m *MockClient) LogEntries(parentType, parentID, logServiceID string, top, skip int) (*LogEntriesResult, error) {
	m.tracker.recordSuccess()
	allEntries := []LogEntryData{
		{ID: "1", Severity: "OK", Created: "2025-01-15T10:00:00Z", Message: "System powered on", MessageID: "Base.1.0.PowerOn", EntryType: "SEL"},
		{ID: "2", Severity: "Warning", Created: "2025-01-15T10:05:00Z", Message: "Temperature above threshold", MessageID: "Base.1.0.TempWarning", EntryType: "SEL"},
		{ID: "3", Severity: "OK", Created: "2025-01-15T10:10:00Z", Message: "Temperature normal", MessageID: "Base.1.0.TempNormal", EntryType: "SEL"},
	}

	start := skip
	if start > len(allEntries) {
		start = len(allEntries)
	}
	end := len(allEntries)
	if top > 0 && start+top < end {
		end = start + top
	}

	result := &LogEntriesResult{
		Entries:    allEntries[start:end],
		TotalCount: len(allEntries),
	}
	if end < len(allEntries) {
		result.NextLink = fmt.Sprintf("/redfish/v1/%s/%s/LogServices/%s/Entries?$skip=%d",
			capitalizeParentType(parentType), parentID, logServiceID, end)
	}
	return result, nil
}

func (m *MockClient) GetTask(taskURI string) (*TaskData, error) {
	m.tracker.recordSuccess()
	return &TaskData{
		ID: "Task-1", Name: "Firmware Update", TaskState: "Running", TaskStatus: "OK",
		StartTime: "2025-01-15T12:00:00Z", PercentComplete: 50,
		URI: "/redfish/v1/TaskService/Tasks/Task-1",
	}, nil
}

func (m *MockClient) GetTaskMonitor(monitorURI string) (*TaskMonitorResult, error) {
	m.tracker.recordSuccess()
	return &TaskMonitorResult{
		HTTPStatus: 200,
		Complete:   true,
		Task: &TaskData{
			ID: "Task-1", Name: "Firmware Update", TaskState: "Completed", TaskStatus: "OK",
			StartTime: "2025-01-15T12:00:00Z", EndTime: "2025-01-15T12:05:00Z", PercentComplete: 100,
			URI: "/redfish/v1/TaskService/Tasks/Task-1",
		},
	}, nil
}

func (m *MockClient) ResetSystem(id string, resetType string) (*AsyncResult, error) {
	m.tracker.recordSuccess()
	return &AsyncResult{
		Accepted: true, TaskURI: "/redfish/v1/TaskService/Tasks/Task-Reset-1",
		TaskMonitorURI: "/redfish/v1/TaskMonitor/Reset-1", InitialHTTPCode: 202,
		Message: fmt.Sprintf("System %s reset (%s) accepted", id, resetType),
	}, nil
}

func (m *MockClient) ResetManager(id string, resetType string) (*AsyncResult, error) {
	m.tracker.recordSuccess()
	return &AsyncResult{
		Accepted: false, InitialHTTPCode: 200,
		Message: fmt.Sprintf("Manager %s reset (%s) completed", id, resetType),
	}, nil
}

func (m *MockClient) SetSystemBoot(id string, boot BootOverride, ifMatch string) error {
	m.tracker.recordSuccess()
	return nil
}

func (m *MockClient) SetLocationIndicator(resourceType, id string, active bool, ifMatch string) error {
	m.tracker.recordSuccess()
	return nil
}

func (m *MockClient) SimpleUpdate(params SimpleUpdateParams) (*AsyncResult, error) {
	m.tracker.recordSuccess()
	return &AsyncResult{
		Accepted: true, TaskURI: "/redfish/v1/TaskService/Tasks/Task-Update-1",
		TaskMonitorURI: "/redfish/v1/TaskMonitor/Update-1", InitialHTTPCode: 202,
		Message: fmt.Sprintf("Simple update from %s accepted", params.ImageURI),
	}, nil
}

func (m *MockClient) MultipartHTTPPushUpdate(params MultipartPushParams) (*AsyncResult, error) {
	m.tracker.recordSuccess()
	return &AsyncResult{
		Accepted: true, TaskURI: "/redfish/v1/TaskService/Tasks/Task-Push-1",
		TaskMonitorURI: "/redfish/v1/TaskMonitor/Push-1", InitialHTTPCode: 202,
		Message: fmt.Sprintf("Multipart push update from %s accepted", params.FilePath),
	}, nil
}

func (m *MockClient) StartUpdate() (*AsyncResult, error) {
	m.tracker.recordSuccess()
	return &AsyncResult{
		Accepted: true, TaskURI: "/redfish/v1/TaskService/Tasks/Task-Start-1",
		TaskMonitorURI: "/redfish/v1/TaskMonitor/Start-1", InitialHTTPCode: 202,
		Message: "Update start accepted",
	}, nil
}

func (m *MockClient) Status() ClientStatus {
	st := m.tracker.status()
	st.Connected = true
	return st
}

func (m *MockClient) Close() error {
	return nil
}

func capitalizeParentType(pt string) string {
	switch strings.ToLower(pt) {
	case "system":
		return "Systems"
	case "manager":
		return "Managers"
	case "chassis":
		return "Chassis"
	default:
		return pt
	}
}

// mockTime is used for deterministic testing.
var mockTime = time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC)
