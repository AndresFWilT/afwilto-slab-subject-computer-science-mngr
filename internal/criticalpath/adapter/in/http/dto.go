package http

import "github.com/afwilto/computer-science-mngr/internal/criticalpath/domain"

// ── Requests ───────────────────────────────────────────────────────────────────

type activityInputDTO struct {
	Name         string   `json:"name"`
	Duration     int      `json:"duration"`
	Predecessors []string `json:"predecessors"`
}

type computeRequest struct {
	Activities []activityInputDTO `json:"activities"`
}

// ── Response data ──────────────────────────────────────────────────────────────

type scheduledActivityDTO struct {
	Name         string   `json:"name"`
	Duration     int      `json:"duration"`
	Predecessors []string `json:"predecessors"`
	EarlyStart   int      `json:"earlyStart"`
	EarlyFinish  int      `json:"earlyFinish"`
	LateStart    int      `json:"lateStart"`
	LateFinish   int      `json:"lateFinish"`
	Slack        int      `json:"slack"`
	IsCritical   bool     `json:"isCritical"`
}

type computeResponseData struct {
	Schedule        []scheduledActivityDTO `json:"schedule"`
	ProjectDuration int                    `json:"projectDuration"`
	CriticalPath    []string               `json:"criticalPath"`
}

// ── Envelopes ──────────────────────────────────────────────────────────────────

type responseEnvelope struct {
	Data any `json:"data"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ── Mapping: wire → domain ─────────────────────────────────────────────────────

func toDomainActivities(dtos []activityInputDTO) []domain.Activity {
	acts := make([]domain.Activity, len(dtos))
	for i, d := range dtos {
		preds := d.Predecessors
		if preds == nil {
			preds = []string{}
		}
		acts[i] = domain.Activity{
			Name:         d.Name,
			Duration:     d.Duration,
			Predecessors: preds,
		}
	}
	return acts
}

// ── Mapping: domain → wire ─────────────────────────────────────────────────────

func toResponseData(proj domain.Project) computeResponseData {
	schedule := make([]scheduledActivityDTO, len(proj.Schedule))
	for i, a := range proj.Schedule {
		preds := a.Predecessors
		if preds == nil {
			preds = []string{}
		}
		schedule[i] = scheduledActivityDTO{
			Name:         a.Name,
			Duration:     a.Duration,
			Predecessors: preds,
			EarlyStart:   a.EarlyStart,
			EarlyFinish:  a.EarlyFinish,
			LateStart:    a.LateStart,
			LateFinish:   a.LateFinish,
			Slack:        a.Slack,
			IsCritical:   a.IsCritical,
		}
	}
	critPath := proj.CriticalPath
	if critPath == nil {
		critPath = []string{}
	}
	return computeResponseData{
		Schedule:        schedule,
		ProjectDuration: proj.ProjectDuration,
		CriticalPath:    critPath,
	}
}
