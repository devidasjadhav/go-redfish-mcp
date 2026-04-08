package redfish

import (
	"sync"
	"time"
)

// Client abstracts Redfish operations for both live and mock implementations.
type Client interface {
	// Discovery and read operations
	ServiceRoot() (*ServiceRootData, error)
	Systems() ([]SystemSummary, error)
	GetSystem(id string) (*SystemDetail, error)
	Managers() ([]ManagerSummary, error)
	GetManager(id string) (*ManagerDetail, error)
	Chassis() ([]ChassisSummary, error)
	UpdateService() (*UpdateServiceData, error)
	FirmwareInventory() ([]InventoryItem, error)
	SoftwareInventory() ([]InventoryItem, error)
	LogServices(parentType, parentID string) ([]LogServiceSummary, error)
	LogEntries(parentType, parentID, logServiceID string, top, skip int) (*LogEntriesResult, error)

	// Task operations
	GetTask(taskURI string) (*TaskData, error)
	GetTaskMonitor(monitorURI string) (*TaskMonitorResult, error)

	// Mutation operations (policy-gated at tool layer)
	ResetSystem(id string, resetType string) (*AsyncResult, error)
	ResetManager(id string, resetType string) (*AsyncResult, error)
	SetSystemBoot(id string, boot BootOverride, ifMatch string) error
	SetLocationIndicator(resourceType, id string, active bool, ifMatch string) error
	SimpleUpdate(params SimpleUpdateParams) (*AsyncResult, error)
	MultipartHTTPPushUpdate(params MultipartPushParams) (*AsyncResult, error)
	StartUpdate() (*AsyncResult, error)

	// Diagnostics
	Status() ClientStatus
	Close() error
}

// ClientConfig holds connection parameters for creating a live client.
type ClientConfig struct {
	Endpoint            string
	Username            string
	Password            string
	SessionID           string
	SessionToken        string
	BasicAuth           bool
	InsecureSkipVerify  bool
	RequestTimeout      time.Duration
	TLSHandshakeTimeout time.Duration
	ReuseConnections    bool
	MaxConcurrentReqs   int
}

// ClientStatus exposes operational diagnostics.
type ClientStatus struct {
	Endpoint           string           `json:"endpoint"`
	AuthMode           string           `json:"auth_mode"`
	Connected          bool             `json:"connected"`
	TotalOps           int64            `json:"total_ops"`
	FailuresByCategory map[string]int64 `json:"failures_by_category"`
	LastError          string           `json:"last_error,omitempty"`
	LastErrorTime      *time.Time       `json:"last_error_time,omitempty"`
}

// AsyncResult is returned by operations that may be asynchronous (HTTP 202).
type AsyncResult struct {
	Accepted        bool   `json:"accepted"`
	TaskURI         string `json:"task_uri,omitempty"`
	TaskMonitorURI  string `json:"task_monitor_uri,omitempty"`
	InitialHTTPCode int    `json:"initial_http_status,omitempty"`
	Message         string `json:"message"`
}

// ServiceRootData holds normalized service root information.
type ServiceRootData struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Vendor          string `json:"vendor"`
	Product         string `json:"product"`
	RedfishVersion  string `json:"redfish_version"`
	UUID            string `json:"uuid,omitempty"`
	ProtocolFeatures map[string]interface{} `json:"protocol_features,omitempty"`
}

// SystemSummary is a brief overview of a computer system.
type SystemSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PowerState string `json:"power_state"`
	Health     string `json:"health"`
	URI        string `json:"uri"`
}

// SystemDetail is a full computer system representation.
type SystemDetail struct {
	ID              string                 `json:"id"`
	Name            string                 `json:"name"`
	Manufacturer    string                 `json:"manufacturer,omitempty"`
	Model           string                 `json:"model,omitempty"`
	SerialNumber    string                 `json:"serial_number,omitempty"`
	PowerState      string                 `json:"power_state"`
	Health          string                 `json:"health"`
	State           string                 `json:"state"`
	BIOSVersion     string                 `json:"bios_version,omitempty"`
	HostName        string                 `json:"host_name,omitempty"`
	IndicatorLED    string                 `json:"indicator_led,omitempty"`
	Boot            map[string]interface{} `json:"boot,omitempty"`
	ProcessorSummary map[string]interface{} `json:"processor_summary,omitempty"`
	MemorySummary   map[string]interface{} `json:"memory_summary,omitempty"`
	ETag            string                 `json:"etag,omitempty"`
	URI             string                 `json:"uri"`
	AllowedResets   []string               `json:"allowed_resets,omitempty"`
}

// ManagerSummary is a brief overview of a BMC/manager.
type ManagerSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"manager_type"`
	Health     string `json:"health"`
	URI        string `json:"uri"`
}

// ManagerDetail is a full manager representation.
type ManagerDetail struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Type          string   `json:"manager_type"`
	Model         string   `json:"model,omitempty"`
	FirmwareVersion string `json:"firmware_version,omitempty"`
	Health        string   `json:"health"`
	State         string   `json:"state"`
	PowerState    string   `json:"power_state,omitempty"`
	ETag          string   `json:"etag,omitempty"`
	URI           string   `json:"uri"`
	AllowedResets []string `json:"allowed_resets,omitempty"`
}

// ChassisSummary is a brief overview of a chassis.
type ChassisSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"chassis_type"`
	Health     string `json:"health"`
	URI        string `json:"uri"`
}

// UpdateServiceData holds update service details.
type UpdateServiceData struct {
	ID                    string   `json:"id"`
	Name                  string   `json:"name"`
	ServiceEnabled        bool     `json:"service_enabled"`
	MultipartSupported    bool     `json:"multipart_supported"`
	PushURI               string   `json:"push_uri,omitempty"`
	MultipartPushURI      string   `json:"multipart_push_uri,omitempty"`
	SupportedTransferProtocols []string `json:"supported_transfer_protocols,omitempty"`
	MaxImageSizeBytes     int64    `json:"max_image_size_bytes,omitempty"`
	URI                   string   `json:"uri"`
}

// InventoryItem represents a firmware or software inventory entry.
type InventoryItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	Updateable   bool   `json:"updateable"`
	Manufacturer string `json:"manufacturer,omitempty"`
	URI          string `json:"uri"`
}

// LogServiceSummary is a brief overview of a log service.
type LogServiceSummary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	EntryCount  int    `json:"entry_count,omitempty"`
	URI         string `json:"uri"`
}

// LogEntriesResult holds paginated log entries.
type LogEntriesResult struct {
	Entries    []LogEntryData `json:"entries"`
	TotalCount int            `json:"total_count"`
	NextLink   string         `json:"next_link,omitempty"`
}

// LogEntryData represents a single log entry.
type LogEntryData struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Severity  string `json:"severity"`
	Created   string `json:"created"`
	Message   string `json:"message"`
	MessageID string `json:"message_id,omitempty"`
	EntryType string `json:"entry_type,omitempty"`
}

// TaskData represents a Redfish task.
type TaskData struct {
	ID          string                   `json:"id"`
	Name        string                   `json:"name,omitempty"`
	TaskState   string                   `json:"task_state"`
	TaskStatus  string                   `json:"task_status"`
	StartTime   string                   `json:"start_time,omitempty"`
	EndTime     string                   `json:"end_time,omitempty"`
	PercentComplete int                  `json:"percent_complete,omitempty"`
	Messages    []map[string]interface{} `json:"messages,omitempty"`
	URI         string                   `json:"uri"`
}

// TaskMonitorResult holds the result of polling a task monitor.
type TaskMonitorResult struct {
	HTTPStatus int                    `json:"http_status"`
	Complete   bool                   `json:"complete"`
	Task       *TaskData              `json:"task,omitempty"`
	Headers    map[string]string      `json:"headers,omitempty"`
	Body       map[string]interface{} `json:"body,omitempty"`
}

// BootOverride holds boot configuration parameters.
type BootOverride struct {
	Target  string `json:"boot_source_override_target"`
	Enabled string `json:"boot_source_override_enabled,omitempty"`
}

// SimpleUpdateParams holds parameters for a simple firmware update.
type SimpleUpdateParams struct {
	ImageURI           string   `json:"image_uri"`
	Targets            []string `json:"targets,omitempty"`
	TransferProtocol   string   `json:"transfer_protocol,omitempty"`
	ForceUpdate        bool     `json:"force_update,omitempty"`
	OperationApplyTime string   `json:"operation_apply_time,omitempty"`
}

// MultipartPushParams holds parameters for multipart HTTP push update.
type MultipartPushParams struct {
	FilePath           string   `json:"file_path"`
	Targets            []string `json:"targets,omitempty"`
	OperationApplyTime string   `json:"operation_apply_time,omitempty"`
	ForceUpdate        bool     `json:"force_update,omitempty"`
}

// statusTracker provides thread-safe operation tracking.
type statusTracker struct {
	mu                 sync.Mutex
	endpoint           string
	authMode           string
	connected          bool
	totalOps           int64
	failuresByCategory map[string]int64
	lastError          string
	lastErrorTime      *time.Time
}

func newStatusTracker(endpoint, authMode string) *statusTracker {
	return &statusTracker{
		endpoint:           endpoint,
		authMode:           authMode,
		failuresByCategory: make(map[string]int64),
	}
}

func (s *statusTracker) recordSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.totalOps++
}

func (s *statusTracker) recordFailure(category string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.totalOps++
	s.failuresByCategory[category]++
	s.lastError = err.Error()
	now := time.Now()
	s.lastErrorTime = &now
}

func (s *statusTracker) setConnected(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connected = v
}

func (s *statusTracker) status() ClientStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	cats := make(map[string]int64, len(s.failuresByCategory))
	for k, v := range s.failuresByCategory {
		cats[k] = v
	}
	return ClientStatus{
		Endpoint:           s.endpoint,
		AuthMode:           s.authMode,
		Connected:          s.connected,
		TotalOps:           s.totalOps,
		FailuresByCategory: cats,
		LastError:          s.lastError,
		LastErrorTime:      s.lastErrorTime,
	}
}
