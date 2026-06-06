package http

import "github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"

// ── Wire types ─────────────────────────────────────────────────────────────────

type cursorSlotDTO struct {
	Index         int    `json:"index"`
	Key           string `json:"key"`
	LeftIndex     int    `json:"leftIndex"`
	RightIndex    int    `json:"rightIndex"`
	BalanceFactor int    `json:"balanceFactor"`
}

type cursorStateDTO struct {
	Name         string          `json:"name"`
	Capacity     int             `json:"capacity"`
	RootIndex    int             `json:"rootIndex"`
	NextFreeSlot int             `json:"nextFreeSlot"`
	Slots        []cursorSlotDTO `json:"slots"`
}

type operationDTO struct {
	Type               string   `json:"type"`
	Key                string   `json:"key"`
	LetterSumKey       int      `json:"letterSumKey"`
	PlacedAtIndex      *int     `json:"placedAtIndex,omitempty"`
	FreedIndex         *int     `json:"freedIndex,omitempty"`
	RotationsPerformed []string `json:"rotationsPerformed"`
}

type operationResultDTO struct {
	Cursor    cursorStateDTO `json:"cursor"`
	Operation operationDTO   `json:"operation"`
}

// ── Requests ───────────────────────────────────────────────────────────────────

type initializeRequest struct {
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

type keyRequest struct {
	Cursor cursorStateDTO `json:"cursor"`
	Key    string         `json:"key"`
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

// ── Mapping: domain → wire ─────────────────────────────────────────────────────

func toCursorStateDTO(tree domain.AVLCursorTree) cursorStateDTO {
	slots := tree.Table.Slots()
	dtoSlots := make([]cursorSlotDTO, len(slots))
	for i, s := range slots {
		dtoSlots[i] = cursorSlotDTO{
			Index:         s.Index,
			Key:           s.Key,
			LeftIndex:     s.LeftIndex,
			RightIndex:    s.RightIndex,
			BalanceFactor: s.BalanceFactor,
		}
	}
	return cursorStateDTO{
		Name:         tree.Table.Name,
		Capacity:     tree.Table.Capacity,
		RootIndex:    tree.Table.RootIndex,
		NextFreeSlot: tree.Table.NextFreeSlot(),
		Slots:        dtoSlots,
	}
}

func toRotationStrings(rots []domain.RotationType) []string {
	out := make([]string, len(rots))
	for i, r := range rots {
		out[i] = string(r)
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// ── Mapping: wire → domain ─────────────────────────────────────────────────────

func toDomainTree(dto cursorStateDTO) (domain.AVLCursorTree, error) {
	slots := make([]domain.CursorSlot, len(dto.Slots))
	for i, s := range dto.Slots {
		slots[i] = domain.CursorSlot{
			Index:         s.Index,
			Key:           s.Key,
			LeftIndex:     s.LeftIndex,
			RightIndex:    s.RightIndex,
			BalanceFactor: s.BalanceFactor,
		}
	}
	table, err := domain.RestoreTree(dto.Name, dto.Capacity, dto.RootIndex, slots)
	if err != nil {
		return domain.AVLCursorTree{}, err
	}
	return domain.AVLCursorTree{Table: table}, nil
}
