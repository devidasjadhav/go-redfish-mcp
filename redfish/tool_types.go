package redfish

// EmptyArgs is used for tools that take no arguments.
type EmptyArgs struct{}

// SystemIDArgs identifies a single computer system.
type SystemIDArgs struct {
	HostID   string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	SystemID string `json:"system_id" jsonschema:"description:System identifier or URI"`
}

// ManagerIDArgs identifies a single manager/BMC.
type ManagerIDArgs struct {
	HostID    string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	ManagerID string `json:"manager_id" jsonschema:"description:Manager identifier or URI"`
}

// LogServicesArgs identifies the parent resource for log services.
type LogServicesArgs struct {
	HostID     string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	ParentType string `json:"parent_type" jsonschema:"description:Parent resource type: system or manager or chassis"`
	ParentID   string `json:"parent_id" jsonschema:"description:Parent resource identifier"`
}

// LogEntriesArgs specifies parameters for reading log entries.
type LogEntriesArgs struct {
	HostID       string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	ParentType   string `json:"parent_type" jsonschema:"description:Parent resource type: system or manager or chassis"`
	ParentID     string `json:"parent_id" jsonschema:"description:Parent resource identifier"`
	LogServiceID string `json:"log_service_id" jsonschema:"description:Log service identifier"`
	Top          *int   `json:"top,omitempty" jsonschema:"description:Max entries to return"`
	Skip         *int   `json:"skip,omitempty" jsonschema:"description:Entries to skip for pagination"`
}

// ResetSystemArgs specifies parameters for resetting a system.
type ResetSystemArgs struct {
	HostID    string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	SystemID  string `json:"system_id" jsonschema:"description:System identifier"`
	ResetType string `json:"reset_type" jsonschema:"description:Reset type (e.g. ForceRestart GracefulShutdown ForceOff On)"`
}

// ResetManagerArgs specifies parameters for resetting a manager.
type ResetManagerArgs struct {
	HostID    string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	ManagerID string `json:"manager_id" jsonschema:"description:Manager identifier"`
	ResetType string `json:"reset_type" jsonschema:"description:Reset type (e.g. ForceRestart GracefulRestart)"`
}

// SetBootArgs specifies boot override parameters.
type SetBootArgs struct {
	HostID                    string  `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	SystemID                  string  `json:"system_id" jsonschema:"description:System identifier"`
	BootSourceOverrideTarget  string  `json:"boot_source" jsonschema:"description:Boot source override target (e.g. Pxe Hdd Cd BiosSetup)"`
	BootSourceOverrideEnabled *string `json:"boot_source_enabled,omitempty" jsonschema:"description:Once or Continuous or Disabled"`
	IfMatch                   *string `json:"if_match,omitempty" jsonschema:"description:ETag value for conditional update"`
}

// LocationIndicatorArgs specifies location indicator parameters.
type LocationIndicatorArgs struct {
	HostID       string  `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	ResourceType string  `json:"resource_type" jsonschema:"description:Resource type: system or chassis or manager"`
	ResourceID   string  `json:"resource_id" jsonschema:"description:Resource identifier"`
	Active       bool    `json:"active" jsonschema:"description:true to turn on the location indicator"`
	IfMatch      *string `json:"if_match,omitempty" jsonschema:"description:ETag value for conditional update"`
}

// SimpleUpdateArgs specifies parameters for a simple firmware update.
type SimpleUpdateArgs struct {
	HostID             string   `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	ImageURI           string   `json:"image_uri" jsonschema:"description:URI of the firmware image"`
	Targets            []string `json:"targets,omitempty" jsonschema:"description:Target URIs to update"`
	TransferProtocol   *string  `json:"transfer_protocol,omitempty" jsonschema:"description:Transfer protocol (HTTP HTTPS TFTP etc)"`
	ForceUpdate        *bool    `json:"force_update,omitempty" jsonschema:"description:Force update even if version matches"`
	OperationApplyTime *string  `json:"operation_apply_time,omitempty" jsonschema:"description:When to apply (Immediate OnReset AtMaintenanceWindowStart)"`
}

// MultipartPushUpdateArgs specifies parameters for multipart HTTP push update.
type MultipartPushUpdateArgs struct {
	HostID             string   `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	FilePath           string   `json:"file_path" jsonschema:"description:Local path to firmware image file"`
	Targets            []string `json:"targets,omitempty" jsonschema:"description:Target URIs to update"`
	OperationApplyTime *string  `json:"operation_apply_time,omitempty" jsonschema:"description:When to apply (Immediate OnReset)"`
	ForceUpdate        *bool    `json:"force_update,omitempty" jsonschema:"description:Force update even if version matches"`
}

// StartUpdateArgs is empty since StartUpdate takes no parameters.
type StartUpdateArgs = EmptyArgs

// TaskArgs identifies a Redfish task.
type TaskArgs struct {
	HostID  string `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	TaskURI string `json:"task_uri" jsonschema:"description:Task URI or task ID"`
}

// TaskMonitorArgs specifies parameters for polling a task monitor.
type TaskMonitorArgs struct {
	HostID       string  `json:"host_id,omitempty" jsonschema:"description:Optional host identifier for multi-host mode"`
	MonitorURI   string  `json:"monitor_uri" jsonschema:"description:Task monitor URI"`
	Wait         *bool   `json:"wait,omitempty" jsonschema:"description:Wait for task completion"`
	WaitTimeout  *string `json:"wait_timeout,omitempty" jsonschema:"description:Max wait duration (e.g. 5m 30s)"`
	PollInterval *string `json:"poll_interval,omitempty" jsonschema:"description:Poll interval (e.g. 10s 30s)"`
}
