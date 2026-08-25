package domain

import "time"

type ConditionReport struct {
	ID                   string    `json:"i_d"`
	ExhibitID            string    `json:"exhibit_i_d"`
	ObservedAt           time.Time `json:"observed_at"`
	ObservedBy           string    `json:"observed_by"`
	LightExposure        bool      `json:"light_exposure"`
	SurfaceDust          string    `json:"surface_dust"`
	HumidityIndicator    string    `json:"humidity_indicator"`
	TemperatureIndicator string    `json:"temperature_indicator"`
	FrameStability       string    `json:"frame_stability"`
	MountingStability    bool      `json:"mounting_stability"`
	PigmentCondition     time.Time `json:"pigment_condition"`
	PaperCondition       time.Time `json:"paper_condition"`
	TextileCondition     time.Time `json:"textile_condition"`
	MetalCondition       time.Time `json:"metal_condition"`
	CeramicCondition     time.Time `json:"ceramic_condition"`
	WoodCondition        time.Time `json:"wood_condition"`
	GlassCondition       time.Time `json:"glass_condition"`
	PreviousLocation     time.Time `json:"previous_location"`
	SuggestedLocation    time.Time `json:"suggested_location"`
	ActionLevel          int       `json:"action_level"`
	Summary              string    `json:"summary"`
	FollowUpNeeded       bool      `json:"follow_up_needed"`
	FollowUpOwner        bool      `json:"follow_up_owner"`
	FollowUpBy           time.Time `json:"follow_up_by"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type EnvironmentalReading struct {
	ID                 string    `json:"i_d"`
	GalleryID          string    `json:"gallery_i_d"`
	CapturedAt         time.Time `json:"captured_at"`
	SensorName         string    `json:"sensor_name"`
	SensorZone         string    `json:"sensor_zone"`
	TemperatureCelsius string    `json:"temperature_celsius"`
	RelativeHumidity   string    `json:"relative_humidity"`
	LightLux           int       `json:"light_lux"`
	UltravioletIndex   int       `json:"ultraviolet_index"`
	ParticulateLevel   int       `json:"particulate_level"`
	VibrationLevel     int       `json:"vibration_level"`
	DoorOpenMinutes    int       `json:"door_open_minutes"`
	VisitorDensity     bool      `json:"visitor_density"`
	ControlMode        string    `json:"control_mode"`
	CalibrationState   string    `json:"calibration_state"`
	CaptureSource      string    `json:"capture_source"`
	ReviewedBy         bool      `json:"reviewed_by"`
	ReviewState        string    `json:"review_state"`
	ReviewNote         string    `json:"review_note"`
	ThresholdProfile   string    `json:"threshold_profile"`
	OutlierDetected    bool      `json:"outlier_detected"`
	OutlierReason      time.Time `json:"outlier_reason"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type MountingPlan struct {
	ID                       string    `json:"i_d"`
	ExhibitID                string    `json:"exhibit_i_d"`
	RotationID               string    `json:"rotation_i_d"`
	GalleryID                string    `json:"gallery_i_d"`
	MountType                string    `json:"mount_type"`
	MountMaterial            string    `json:"mount_material"`
	MountColor               string    `json:"mount_color"`
	MountHeightMM            int       `json:"mount_height_m_m"`
	MountWidthMM             int       `json:"mount_width_m_m"`
	MountDepthMM             int       `json:"mount_depth_m_m"`
	FixingCount              int       `json:"fixing_count"`
	FixingType               string    `json:"fixing_type"`
	BackingRequired          bool      `json:"backing_required"`
	GlazingRequired          bool      `json:"glazing_required"`
	GlazingType              bool      `json:"glazing_type"`
	LabelPosition            time.Time `json:"label_position"`
	LightingAngle            bool      `json:"lighting_angle"`
	ViewingDistanceMM        int       `json:"viewing_distance_m_m"`
	AccessibilityClearanceMM string    `json:"accessibility_clearance_m_m"`
	InstallationSequence     string    `json:"installation_sequence"`
	PreparedBy               string    `json:"prepared_by"`
	CheckedBy                string    `json:"checked_by"`
	ApprovedBy               string    `json:"approved_by"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type HandlingInstruction struct {
	ID                    string    `json:"i_d"`
	ExhibitID             string    `json:"exhibit_i_d"`
	Revision              time.Time `json:"revision"`
	Title                 string    `json:"title"`
	Scope                 string    `json:"scope"`
	GloveRequirement      string    `json:"glove_requirement"`
	LiftPoint             string    `json:"lift_point"`
	SupportRequirement    string    `json:"support_requirement"`
	PackingMaterial       string    `json:"packing_material"`
	ClimateBuffer         bool      `json:"climate_buffer"`
	MaximumTiltDegrees    int       `json:"maximum_tilt_degrees"`
	MaximumCarryDistanceM int       `json:"maximum_carry_distance_m"`
	TwoPersonLift         bool      `json:"two_person_lift"`
	PhotographyAllowed    bool      `json:"photography_allowed"`
	TouchUpAllowed        bool      `json:"touch_up_allowed"`
	EscalationContact     string    `json:"escalation_contact"`
	EscalationCondition   time.Time `json:"escalation_condition"`
	BeforeMoveCheck       string    `json:"before_move_check"`
	AfterMoveCheck        string    `json:"after_move_check"`
	WrittenBy             string    `json:"written_by"`
	ReviewedBy            bool      `json:"reviewed_by"`
	EffectiveOn           time.Time `json:"effective_on"`
	RetiredOn             time.Time `json:"retired_on"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type GalleryChecklist struct {
	ID                      string    `json:"i_d"`
	GalleryID               string    `json:"gallery_i_d"`
	RotationID              string    `json:"rotation_i_d"`
	ChecklistDate           string    `json:"checklist_date"`
	PreparedBy              string    `json:"prepared_by"`
	EmergencyExitClear      bool      `json:"emergency_exit_clear"`
	FloorLoadVerified       bool      `json:"floor_load_verified"`
	CaseSealsVerified       bool      `json:"case_seals_verified"`
	LightingConfigured      bool      `json:"lighting_configured"`
	ClimateControlsVerified bool      `json:"climate_controls_verified"`
	LabelsPlaced            bool      `json:"labels_placed"`
	BarriersPlaced          bool      `json:"barriers_placed"`
	RouteClear              bool      `json:"route_clear"`
	ToolsStaged             bool      `json:"tools_staged"`
	TeamBriefed             bool      `json:"team_briefed"`
	SafetyReviewComplete    bool      `json:"safety_review_complete"`
	PhotographyComplete     bool      `json:"photography_complete"`
	OpeningNotes            string    `json:"opening_notes"`
	ClosingNotes            string    `json:"closing_notes"`
	ExceptionCount          int       `json:"exception_count"`
	ExceptionSummary        string    `json:"exception_summary"`
	SignedBy                string    `json:"signed_by"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type LabelDraft struct {
	ID                string    `json:"i_d"`
	ExhibitID         string    `json:"exhibit_i_d"`
	RotationID        string    `json:"rotation_i_d"`
	Language          string    `json:"language"`
	TitleLine         string    `json:"title_line"`
	SubtitleLine      string    `json:"subtitle_line"`
	ArtistLine        string    `json:"artist_line"`
	DateLine          string    `json:"date_line"`
	MaterialLine      string    `json:"material_line"`
	OriginLine        string    `json:"origin_line"`
	CollectionLine    string    `json:"collection_line"`
	CreditLine        string    `json:"credit_line"`
	AccessibilityText string    `json:"accessibility_text"`
	ShortDescription  time.Time `json:"short_description"`
	LongDescription   time.Time `json:"long_description"`
	ReadingLevel      int       `json:"reading_level"`
	ProofreadBy       string    `json:"proofread_by"`
	ProofreadAt       time.Time `json:"proofread_at"`
	PrintStatus       string    `json:"print_status"`
	PlacementCode     string    `json:"placement_code"`
	Revision          time.Time `json:"revision"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type LoanProfile struct {
	ID                     string    `json:"i_d"`
	ExhibitID              string    `json:"exhibit_i_d"`
	OwningInstitution      time.Time `json:"owning_institution"`
	ContactName            string    `json:"contact_name"`
	ContactRole            string    `json:"contact_role"`
	ContactEmail           string    `json:"contact_email"`
	ReferenceCode          string    `json:"reference_code"`
	InsuranceCategory      string    `json:"insurance_category"`
	TravelRestriction      time.Time `json:"travel_restriction"`
	CourierRequired        bool      `json:"courier_required"`
	PackingSpecification   time.Time `json:"packing_specification"`
	CaseRequirement        bool      `json:"case_requirement"`
	ClimateRequirement     bool      `json:"climate_requirement"`
	LightRequirement       bool      `json:"light_requirement"`
	SecurityRequirement    bool      `json:"security_requirement"`
	PhotographyRestriction time.Time `json:"photography_restriction"`
	DisplayDurationDays    int       `json:"display_duration_days"`
	RestDurationDays       int       `json:"rest_duration_days"`
	ReviewDate             string    `json:"review_date"`
	ExpiryDate             string    `json:"expiry_date"`
	InternalNote           string    `json:"internal_note"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type InstallationRecord struct {
	ID                 string    `json:"i_d"`
	RotationID         string    `json:"rotation_i_d"`
	ExhibitID          string    `json:"exhibit_i_d"`
	GalleryID          string    `json:"gallery_i_d"`
	InstalledAt        time.Time `json:"installed_at"`
	InstalledBy        string    `json:"installed_by"`
	WitnessedBy        string    `json:"witnessed_by"`
	MountingPlanID     string    `json:"mounting_plan_i_d"`
	CaseIdentifier     bool      `json:"case_identifier"`
	PositionCode       string    `json:"position_code"`
	Orientation        time.Time `json:"orientation"`
	HeightMM           int       `json:"height_m_m"`
	LightingPreset     bool      `json:"lighting_preset"`
	ConditionBefore    string    `json:"condition_before"`
	ConditionAfter     string    `json:"condition_after"`
	ToolCheckComplete  bool      `json:"tool_check_complete"`
	LabelCheckComplete bool      `json:"label_check_complete"`
	PhotoReference     bool      `json:"photo_reference"`
	IssueReported      bool      `json:"issue_reported"`
	IssueDescription   time.Time `json:"issue_description"`
	RemovedAt          time.Time `json:"removed_at"`
	RemovalBy          string    `json:"removal_by"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type ConservationAlert struct {
	ID                string    `json:"i_d"`
	ExhibitID         string    `json:"exhibit_i_d"`
	GalleryID         string    `json:"gallery_i_d"`
	ReadingID         string    `json:"reading_i_d"`
	ReportID          string    `json:"report_i_d"`
	Severity          string    `json:"severity"`
	Category          string    `json:"category"`
	Title             string    `json:"title"`
	Description       time.Time `json:"description"`
	DetectedAt        time.Time `json:"detected_at"`
	DetectedBy        string    `json:"detected_by"`
	AcknowledgedAt    time.Time `json:"acknowledged_at"`
	AcknowledgedBy    string    `json:"acknowledged_by"`
	MitigationOwner   string    `json:"mitigation_owner"`
	MitigationState   string    `json:"mitigation_state"`
	MitigationDueAt   time.Time `json:"mitigation_due_at"`
	ResolutionNote    string    `json:"resolution_note"`
	ResolvedAt        time.Time `json:"resolved_at"`
	ResolvedBy        string    `json:"resolved_by"`
	EscalationLevel   int       `json:"escalation_level"`
	EscalationContact string    `json:"escalation_contact"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type RotationBriefing struct {
	ID                   string    `json:"i_d"`
	RotationID           string    `json:"rotation_i_d"`
	BriefingDate         string    `json:"briefing_date"`
	Curator              string    `json:"curator"`
	ConservationLead     string    `json:"conservation_lead"`
	InstallationLead     string    `json:"installation_lead"`
	SecurityLead         bool      `json:"security_lead"`
	GalleryHost          string    `json:"gallery_host"`
	Objective            string    `json:"objective"`
	VisitorNarrative     string    `json:"visitor_narrative"`
	KeyExhibits          string    `json:"key_exhibits"`
	SensitiveExhibits    string    `json:"sensitive_exhibits"`
	InstallationSequence int       `json:"installation_sequence"`
	RemovalSequence      int       `json:"removal_sequence"`
	AccessWindow         string    `json:"access_window"`
	EmergencyPlan        bool      `json:"emergency_plan"`
	ClimatePlan          bool      `json:"climate_plan"`
	LightingPlan         bool      `json:"lighting_plan"`
	CommunicationPlan    string    `json:"communication_plan"`
	OpenQuestions        string    `json:"open_questions"`
	DecisionLog          string    `json:"decision_log"`
	PublishedAt          time.Time `json:"published_at"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type VisitorObservation struct {
	ID                  string    `json:"i_d"`
	RotationID          string    `json:"rotation_i_d"`
	GalleryID           string    `json:"gallery_i_d"`
	ObservedAt          time.Time `json:"observed_at"`
	ObservedBy          string    `json:"observed_by"`
	ObservationZone     string    `json:"observation_zone"`
	DwellSeconds        string    `json:"dwell_seconds"`
	QueueLength         string    `json:"queue_length"`
	CrowdingLevel       int       `json:"crowding_level"`
	AccessibilityIssue  string    `json:"accessibility_issue"`
	LabelVisibility     bool      `json:"label_visibility"`
	LightingComment     bool      `json:"lighting_comment"`
	NoiseLevel          int       `json:"noise_level"`
	PathBlocked         string    `json:"path_blocked"`
	CaseReflection      time.Time `json:"case_reflection"`
	VisitorQuestion     time.Time `json:"visitor_question"`
	SuggestedAdjustment string    `json:"suggested_adjustment"`
	FollowUpOwner       bool      `json:"follow_up_owner"`
	FollowUpState       bool      `json:"follow_up_state"`
	FollowUpDate        bool      `json:"follow_up_date"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type RestCycle struct {
	ID                     string    `json:"i_d"`
	ExhibitID              string    `json:"exhibit_i_d"`
	StartedAt              time.Time `json:"started_at"`
	PlannedEndAt           time.Time `json:"planned_end_at"`
	CompletedAt            time.Time `json:"completed_at"`
	Reason                 time.Time `json:"reason"`
	RequiredDarkDays       int       `json:"required_dark_days"`
	RequiredClimateProfile string    `json:"required_climate_profile"`
	MaximumLightLux        int       `json:"maximum_light_lux"`
	MaximumHumidity        string    `json:"maximum_humidity"`
	MaximumTemperature     string    `json:"maximum_temperature"`
	HandlingRestricted     bool      `json:"handling_restricted"`
	ReviewRequired         bool      `json:"review_required"`
	ReviewOwner            string    `json:"review_owner"`
	ReviewNote             string    `json:"review_note"`
	ReleaseAuthorizedBy    string    `json:"release_authorized_by"`
	ReleaseAuthorizedAt    time.Time `json:"release_authorized_at"`
	NextEligibleAt         time.Time `json:"next_eligible_at"`
	PreviousGalleryID      string    `json:"previous_gallery_i_d"`
	PreviousRotationID     string    `json:"previous_rotation_i_d"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}
type DisplayAsset struct {
	ID                string    `json:"id"`
	RotationID        string    `json:"rotation_id"`
	ExhibitID         string    `json:"exhibit_id"`
	AssetKind         string    `json:"asset_kind"`
	Title             string    `json:"title"`
	Language          string    `json:"language"`
	Format            string    `json:"format"`
	SourceReference   string    `json:"source_reference"`
	AccessibilityText string    `json:"accessibility_text"`
	Caption           string    `json:"caption"`
	Transcript        string    `json:"transcript"`
	CreditText        string    `json:"credit_text"`
	RightsStatement   string    `json:"rights_statement"`
	PlacementCode     string    `json:"placement_code"`
	DisplayHeightMM   int       `json:"display_height_m_m"`
	DisplayWidthMM    int       `json:"display_width_m_m"`
	ViewingDistanceMM int       `json:"viewing_distance_m_m"`
	LightingPreset    string    `json:"lighting_preset"`
	ProofState        string    `json:"proof_state"`
	ProofreadBy       string    `json:"proofread_by"`
	ProducedBy        string    `json:"produced_by"`
	InstalledAt       time.Time `json:"installed_at"`
	RetiredAt         time.Time `json:"retired_at"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type SecurityWalkthrough struct {
	ID                  string    `json:"id"`
	GalleryID           string    `json:"gallery_id"`
	RotationID          string    `json:"rotation_id"`
	WalkthroughAt       time.Time `json:"walkthrough_at"`
	ConductedBy         string    `json:"conducted_by"`
	AccessPoint         string    `json:"access_point"`
	CaseLockState       string    `json:"case_lock_state"`
	CameraCoverage      string    `json:"camera_coverage"`
	SightlineNotes      string    `json:"sightline_notes"`
	BarrierState        string    `json:"barrier_state"`
	EmergencyRouteState string    `json:"emergency_route_state"`
	KeyControlState     string    `json:"key_control_state"`
	AlarmPanelState     string    `json:"alarm_panel_state"`
	NightLightingState  string    `json:"night_lighting_state"`
	GuardBriefingState  string    `json:"guard_briefing_state"`
	IncidentContact     string    `json:"incident_contact"`
	IssueCount          int       `json:"issue_count"`
	IssueSummary        string    `json:"issue_summary"`
	EscalationRequired  bool      `json:"escalation_required"`
	EscalationOwner     string    `json:"escalation_owner"`
	ResolvedAt          time.Time `json:"resolved_at"`
	ResolvedBy          string    `json:"resolved_by"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type TeamBriefing struct {
	ID                     string    `json:"id"`
	RotationID             string    `json:"rotation_id"`
	GalleryID              string    `json:"gallery_id"`
	BriefingAt             time.Time `json:"briefing_at"`
	Facilitator            string    `json:"facilitator"`
	AttendeeNames          []string  `json:"attendee_names"`
	Purpose                string    `json:"purpose"`
	OpeningWindow          string    `json:"opening_window"`
	InstallationSequence   []string  `json:"installation_sequence"`
	RemovalSequence        []string  `json:"removal_sequence"`
	SensitiveHandlingNotes string    `json:"sensitive_handling_notes"`
	ClimateControlNotes    string    `json:"climate_control_notes"`
	LightingControlNotes   string    `json:"lighting_control_notes"`
	AccessibilityNotes     string    `json:"accessibility_notes"`
	VisitorFlowNotes       string    `json:"visitor_flow_notes"`
	SecurityNotes          string    `json:"security_notes"`
	EmergencyNotes         string    `json:"emergency_notes"`
	DecisionSummary        string    `json:"decision_summary"`
	ActionItems            []string  `json:"action_items"`
	AcknowledgedBy         []string  `json:"acknowledged_by"`
	PublishedAt            time.Time `json:"published_at"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type ClimateException struct {
	ID                  string    `json:"id"`
	GalleryID           string    `json:"gallery_id"`
	RotationID          string    `json:"rotation_id"`
	OpenedAt            time.Time `json:"opened_at"`
	ClosedAt            time.Time `json:"closed_at"`
	DetectedBy          string    `json:"detected_by"`
	ReviewedBy          string    `json:"reviewed_by"`
	ExceptionType       string    `json:"exception_type"`
	Severity            string    `json:"severity"`
	TemperatureObserved string    `json:"temperature_observed"`
	HumidityObserved    string    `json:"humidity_observed"`
	LightObserved       string    `json:"light_observed"`
	ExpectedProfile     string    `json:"expected_profile"`
	AffectedExhibits    []string  `json:"affected_exhibits"`
	ImmediateAction     string    `json:"immediate_action"`
	ContainmentState    string    `json:"containment_state"`
	CommunicationState  string    `json:"communication_state"`
	FollowUpAction      string    `json:"follow_up_action"`
	FollowUpOwner       string    `json:"follow_up_owner"`
	FollowUpDueAt       time.Time `json:"follow_up_due_at"`
	ResolutionSummary   string    `json:"resolution_summary"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}
type ExhibitLocationHistory struct {
	ID              string    `json:"id"`
	ExhibitID       string    `json:"exhibit_id"`
	RecordedAt      time.Time `json:"recorded_at"`
	RecordedBy      string    `json:"recorded_by"`
	FromLocation    string    `json:"from_location"`
	ToLocation      string    `json:"to_location"`
	MovementReason  string    `json:"movement_reason"`
	MovementMethod  string    `json:"movement_method"`
	ContainerID     string    `json:"container_id"`
	EscortName      string    `json:"escort_name"`
	ConditionBefore string    `json:"condition_before"`
	ConditionAfter  string    `json:"condition_after"`
	TemperatureNote string    `json:"temperature_note"`
	HumidityNote    string    `json:"humidity_note"`
	ReceivingPerson string    `json:"receiving_person"`
	CompletionState string    `json:"completion_state"`
	ExceptionNote   string    `json:"exception_note"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type GalleryMaintenanceWindow struct {
	ID                string    `json:"id"`
	GalleryID         string    `json:"gallery_id"`
	StartsAt          time.Time `json:"starts_at"`
	EndsAt            time.Time `json:"ends_at"`
	RequestedBy       string    `json:"requested_by"`
	AuthorizedBy      string    `json:"authorized_by"`
	MaintenanceType   string    `json:"maintenance_type"`
	Scope             string    `json:"scope"`
	AccessRestriction string    `json:"access_restriction"`
	ClimateImpact     string    `json:"climate_impact"`
	LightingImpact    string    `json:"lighting_impact"`
	ExhibitImpact     string    `json:"exhibit_impact"`
	VisitorImpact     string    `json:"visitor_impact"`
	PreparationState  string    `json:"preparation_state"`
	CompletionState   string    `json:"completion_state"`
	CompletionNote    string    `json:"completion_note"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
type ExhibitRotationNote struct {
	ID             string    `json:"id"`
	RotationID     string    `json:"rotation_id"`
	ExhibitID      string    `json:"exhibit_id"`
	WrittenAt      time.Time `json:"written_at"`
	WrittenBy      string    `json:"written_by"`
	Audience       string    `json:"audience"`
	Topic          string    `json:"topic"`
	Detail         string    `json:"detail"`
	Visibility     string    `json:"visibility"`
	AcknowledgedAt time.Time `json:"acknowledged_at"`
	AcknowledgedBy string    `json:"acknowledged_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ArtifactSupportRecord struct {
	ID             string    `json:"id"`
	ExhibitID      string    `json:"exhibit_id"`
	SupportType    string    `json:"support_type"`
	Material       string    `json:"material"`
	PreparedAt     time.Time `json:"prepared_at"`
	PreparedBy     string    `json:"prepared_by"`
	CheckedAt      time.Time `json:"checked_at"`
	CheckedBy      string    `json:"checked_by"`
	FitState       string    `json:"fit_state"`
	LoadState      string    `json:"load_state"`
	AlignmentState string    `json:"alignment_state"`
	CareNote       string    `json:"care_note"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
type ExhibitAccessProfile struct {
	ID                    string    `json:"id"`
	ExhibitID             string    `json:"exhibit_id"`
	WheelchairViewingNote string    `json:"wheelchair_viewing_note"`
	TactileAlternative    string    `json:"tactile_alternative"`
	AudioDescription      string    `json:"audio_description"`
	LargePrintAvailable   bool      `json:"large_print_available"`
	SignLanguageAvailable bool      `json:"sign_language_available"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}
