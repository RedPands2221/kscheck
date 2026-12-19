package types

const (
	AppName                = "kscheck"
	Version                = "3.2.1"
	RepoOwner              = "RedPands2221"
	RepoName               = "kscheck"
	RepoURL                = "https://github.com/RedPands2221/kscheck"
	SteamworksRedistAppID  = "228980"
	DefaultSpacewarSkipID  = "480"
)

type Config struct {
	Version              string   `json:"version"`
	SteamMode            string   `json:"steam_mode"`
	SteamRoot            string   `json:"steam_root"`
	DefaultAppID         string   `json:"default_appid"`
	PreferredProton      string   `json:"preferred_proton"`
	NotifyOnIssues       bool     `json:"notify_on_issues"`
	AutoCheckUpdates     bool     `json:"auto_check_updates"`
	AutoCheckHours       int      `json:"auto_check_hours"`
	LowSpaceWarnGB       int      `json:"low_space_warn_gb"`
	LowSpaceFailGB       int      `json:"low_space_fail_gb"`
	SkipAppIDs           []string `json:"skip_appids"`
	ArchiveLogsDays      int      `json:"archive_logs_days"`
	ShowBenignSteamAppID bool     `json:"show_benign_steam_appid"`
	Theme                string   `json:"theme"`
	LastScanAt           string   `json:"last_scan_at"`
	LastHealthScore      int      `json:"last_health_score"`
}

type Issue struct {
	Severity    string `json:"severity"` // OK | UWAGA | BLAD | INFO
	Category    string `json:"category"`
	Message     string `json:"message"`
	Remediation string `json:"remediation,omitempty"`
	AppID       string `json:"appid,omitempty"`
}

type LibraryInfo struct {
	Path           string   `json:"path"`
	FSType         string   `json:"fstype"`
	MountOpts      string   `json:"mount_opts"`
	TotalBytes     uint64   `json:"total_bytes"`
	FreeBytes      uint64   `json:"free_bytes"`
	UsedPct        float64  `json:"used_pct"`
	RWXOK          bool     `json:"rwx_ok"`
	OwnerOK        bool     `json:"owner_ok"`
	BadOwnerSample string   `json:"bad_owner_sample,omitempty"`
	BrokenSymlinks []string `json:"broken_symlinks"`
	Status         string   `json:"status"`
	Notes          []string `json:"notes"`
}

type AppIDFile struct {
	Path  string `json:"path"`
	Value string `json:"value"`
}

type GameInfo struct {
	AppID            string      `json:"appid"`
	Name             string      `json:"name"`
	Library          string      `json:"library"`
	InstallDir       string      `json:"installdir"`
	GamePath         string      `json:"game_path"`
	ManifestPath     string      `json:"manifest_path"`
	StateFlags       string      `json:"state_flags"`
	StateDesc        string      `json:"state_desc"`
	SizeOnDisk       uint64      `json:"size_on_disk"`
	DirExists        bool        `json:"dir_exists"`
	DirEmpty         bool        `json:"dir_empty"`
	PermsOK          bool        `json:"perms_ok"`
	DownloadingDir   string      `json:"downloading_dir"`
	DownloadingEmpty bool        `json:"downloading_empty"`
	SteamAppIDFiles  []AppIDFile `json:"steam_appid_files"`
	CompatPath       string      `json:"compat_path"`
	CompatIncomplete bool        `json:"compat_incomplete"`
	CompatOwnerOK    bool        `json:"compat_owner_ok"`
	ShaderCachePath  string      `json:"shadercache_path"`
	IsCompatTool     bool        `json:"is_compat_tool"`
	Status           string      `json:"status"`
	Issues           []string    `json:"issues"`
}

type OrphanCompat struct {
	AppID     string `json:"appid"`
	Path      string `json:"path"`
	SizeBytes uint64 `json:"size_bytes"`
	Library   string `json:"library"`
}

type ProtonLog struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	MTime   string `json:"mtime"`
	AgeDays int    `json:"age_days"`
}

type GPUDevice struct {
	Card      string `json:"card"`
	Vendor    string `json:"vendor"`
	Driver    string `json:"driver"`
	DeviceID  string `json:"device_id,omitempty"`
	VRAMBytes uint64 `json:"vram_bytes,omitempty"`
}

type CompatProfile struct {
	ID           string `json:"id"`
	Category     string `json:"category"` // Starsze GPU | Nowsze GPU | Multi-GPU | CPU | Wayland/Obraz | Diagnostyka
	Title        string `json:"title"`
	WhenToUse    string `json:"when_to_use"`
	LaunchOption string `json:"launch_option"` // pusty dla wskazowek sprzetowych/jadra
	KernelHint   string `json:"kernel_hint,omitempty"`
	Caveat       string `json:"caveat,omitempty"`
	Recommended  bool   `json:"recommended"`
	Reason       string `json:"reason,omitempty"`
	Copyable     bool   `json:"copyable"`
}

type CoreInfo struct {
	CPUModel            string      `json:"cpu_model"`
	CPUThreads          int         `json:"cpu_threads"`
	CPUGovernor         string      `json:"cpu_governor"`
	HasSSE42            bool        `json:"has_sse42"`
	HasAVX              bool        `json:"has_avx"`
	HasAVX2             bool        `json:"has_avx2"`
	HasAVX512           bool        `json:"has_avx512"`
	SchedExtState      string      `json:"sched_ext_state"`
	SchedExtOps        string      `json:"sched_ext_ops"`
	MemTotalBytes      uint64      `json:"mem_total_bytes"`
	MemAvailBytes      uint64      `json:"mem_avail_bytes"`
	MemUsedPct         float64     `json:"mem_used_pct"`
	SwapTotalBytes     uint64      `json:"swap_total_bytes"`
	SwapFreeBytes      uint64      `json:"swap_free_bytes"`
	ZramActive         bool        `json:"zram_active"`
	Swappiness         *int        `json:"swappiness"`
	VFSCachePressure   *int        `json:"vfs_cache_pressure"`
	MaxMapCount        *int64      `json:"max_map_count"`
	SplitLockMitigate  *int        `json:"split_lock_mitigate"`
	InotifyMaxWatches   *int64      `json:"inotify_max_watches"`
	FileMax             *int64      `json:"file_max"`
	UsernsClone         *int        `json:"userns_clone"`
	TransparentHugepage string      `json:"transparent_hugepage"`
	NofileSoft          uint64      `json:"nofile_soft"`
	NofileHard         uint64      `json:"nofile_hard"`
	NofileUnlimited    bool        `json:"nofile_unlimited"`
	NvidiaModeset      string      `json:"nvidia_modeset"`
	FstrimTimerActive  string      `json:"fstrim_timer_active"`
	PolkitAgent        string      `json:"polkit_agent"`
	GPUs               []GPUDevice `json:"gpus"`
	KernelCmdlineShort string      `json:"kernel_cmdline_short"`
	UptimeHuman        string      `json:"uptime_human"`
}

type EnvironmentInfo struct {
	DistroID          string          `json:"distro_id"`
	DistroName        string          `json:"distro_name"`
	IsCachyOS         bool            `json:"is_cachyos"`
	IsArchFamily      bool            `json:"is_arch_family"`
	Kernel            string          `json:"kernel"`
	Arch              string          `json:"arch"`
	Desktop           string          `json:"desktop"`
	IsKDE             bool            `json:"is_kde"`
	SessionType       string          `json:"session_type"`
	WaylandDisplay    string          `json:"wayland_display"`
	X11Display        string          `json:"x11_display"`
	XWaylandPresent   bool            `json:"xwayland_present"`
	XDGRuntimeDir     string          `json:"xdg_runtime_dir"`
	AudioOK           bool            `json:"audio_ok"`
	AudioServer       string          `json:"audio_server"`
	PkgManager        string          `json:"pkg_manager"`
	SystemdUserOK     bool            `json:"systemd_user_ok"`
	HomeFSType        string          `json:"home_fstype"`
	HomeMountOpts     string          `json:"home_mount_opts"`
	HomeTotalBytes    uint64          `json:"home_total_bytes"`
	HomeFreeBytes     uint64          `json:"home_free_bytes"`
	HomeUsedPct       float64         `json:"home_used_pct"`
	VulkanICDs        []string        `json:"vulkan_icds"`
	DRINodes          []string        `json:"dri_nodes"`
	DRIRWOK           bool            `json:"dri_rw_ok"`
	Tools             map[string]bool `json:"tools"`
	ProtonLogs        []ProtonLog     `json:"proton_logs"`
	CustomProtonTools []string        `json:"custom_proton_tools"`
	Core              CoreInfo        `json:"core"`
}

type ValidateTarget struct {
	AppID  string `json:"appid"`
	Reason string `json:"reason"`
}

type CompatTarget struct {
	AppID string `json:"appid"`
	Path  string `json:"path"`
}

type ManualCmd struct {
	Desc string `json:"desc"`
	Cmd  string `json:"cmd"`
}

type FixQueue struct {
	EmptyDownloadDirs     []string         `json:"empty_download_dirs"`
	IncompleteCompatDirs  []CompatTarget   `json:"incomplete_compatdirs"`
	OrphanCompatDirs      []OrphanCompat   `json:"orphan_compatdirs"`
	ValidateIDs           []ValidateTarget `json:"validate_ids"`
	ManualCommands        []ManualCmd      `json:"manual_commands"`
	BrokenSymlinks        []string         `json:"broken_symlinks"`
}

type PrivilegedFix struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Category string   `json:"category"` // BEZPIECZNE | GAMING | PAKIETY | UPRAWNIENIA
	Reason   string   `json:"reason"`
	Current  string   `json:"current,omitempty"`
	Target   string   `json:"target,omitempty"`
	Needed   bool     `json:"needed"`
	Preview  string   `json:"preview"`
	Argv     []string `json:"argv"`
}

type ErrMatch struct {
	RuleID      string   `json:"rule_id"`
	Category    string   `json:"category"`
	Severity    string   `json:"severity"`
	Title       string   `json:"title"`
	Cause       string   `json:"cause"`
	FixSteps    []string `json:"fix_steps"`
	FixActionID string   `json:"fix_action_id,omitempty"`
	FixLabel    string   `json:"fix_label,omitempty"`
	Source      string   `json:"source,omitempty"`
	Snippet     string   `json:"snippet,omitempty"`
	AppID       string   `json:"appid,omitempty"`
	Count       int      `json:"count"`
}

type ErrDBStats struct {
	CuratedRules      int `json:"curated_rules"`
	SteamEResults     int `json:"steam_eresults"`
	NamedHRESULT      int `json:"named_hresult"`
	NamedNTSTATUS     int `json:"named_ntstatus"`
	NamedVkResults    int `json:"named_vkresults"`
	NamedLinuxErrno   int `json:"named_linux_errno"`
	NamedPOSIXSignals int `json:"named_posix_signals"`
	DecoderFamilies   int `json:"decoder_families"`
	NumericCodeSpace  string `json:"numeric_code_space"`
}

type AuditReport struct {
	Version                   string          `json:"version"`
	Timestamp                 string          `json:"timestamp"`
	ScanDurationMs            int64           `json:"scan_duration_ms"`
	User                      string          `json:"user"`
	Group                     string          `json:"group"`
	SteamMode                 string          `json:"steam_mode"`
	SteamRoot                 string          `json:"steam_root"`
	SteamRunning              bool            `json:"steam_running"`
	ActiveProcesses           []string        `json:"active_processes"`
	SteamworksRedistInstalled bool            `json:"steamworks_redist_installed"`
	CompatTools               []string        `json:"compat_tools"`
	Libraries                 []LibraryInfo   `json:"libraries"`
	Games                     []GameInfo      `json:"games"`
	Env                       EnvironmentInfo `json:"env"`
	Issues                    []Issue         `json:"issues"`
	LogMatches                []ErrMatch      `json:"log_matches"`
	ErrDBStats                ErrDBStats      `json:"errdb_stats"`
	CompatProfiles            []CompatProfile `json:"compat_profiles"`
	Fixes                     FixQueue        `json:"fixes"`
	PrivilegedFixes           []PrivilegedFix `json:"privileged_fixes"`
	CntOK                     int             `json:"cnt_ok"`
	CntWarn                   int             `json:"cnt_warn"`
	CntFail                   int             `json:"cnt_fail"`
	HealthScore               int             `json:"health_score"`
	Status                    string          `json:"status"`
}

type LiveTestResult struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"` // OK | UWAGA | BLAD | INFO
	Summary    string `json:"summary"`
	Details    string `json:"details"`
	DurationMs int64  `json:"duration_ms"`
}

type ExeFinding struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type MissingExeReport struct {
	InputPath        string       `json:"input_path"`
	Exists           bool         `json:"exists"`
	MatchedAppID     string       `json:"matched_appid"`
	MatchedName      string       `json:"matched_name"`
	MatchedLib       string       `json:"matched_lib"`
	CaseMismatchPath string       `json:"case_mismatch_path"`
	Findings         []ExeFinding `json:"findings"`
	AltMatches       []string     `json:"alt_matches"`
	ExeList          []string     `json:"exe_list"`
}

type UpdateInfo struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	UpdateAvailable bool   `json:"update_available"`
	ReleaseURL      string `json:"release_url"`
	ReleaseNotes    string `json:"release_notes"`
	AssetName       string `json:"asset_name"`
	AssetURL        string `json:"asset_url"`
	UIAssetURL      string `json:"ui_asset_url"`
	ChecksumsURL    string `json:"checksums_url"`
	Error           string `json:"error,omitempty"`
}

type ActionResult struct {
	OK      bool   `json:"ok"`
	Level   string `json:"level"` // OK | UWAGA | BLAD | INFO
	Message string `json:"message"`
}

type FixRunResult struct {
	Logs    []ActionResult `json:"logs"`
	Fixed   int            `json:"fixed"`
	Queued  int            `json:"queued"`
	Skipped int            `json:"skipped"`
	Failed  int            `json:"failed"`
}

type EncyclopediaItem struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Body    []string `json:"body"`
}
