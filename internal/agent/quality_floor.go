package agent


// Quality floor per tab (F2.1): "" (off) | "standard" | "delivery".
// delivery injects a delivery-discipline system prefix each round — writes
// demand verification before completion. It never blocks tool execution;
// it nudges the model, mirroring the original composer qualityFloor.
const (
	QualityFloorStandard = "standard"
	QualityFloorDelivery = "delivery"
)

var qualityFloors = map[string]bool{
	"":                     true,
	QualityFloorStandard:   true,
	QualityFloorDelivery:   true,
}

const deliveryPrefix = "[quality floor: delivery] This turn is under delivery discipline. " +
	"Before finishing: verify every change you claimed (run tests/build where applicable), " +
	"report what was verified and what was not, and do not declare completion with unchecked work."

// SetQualityFloorForTab sets the quality floor for a tab. Empty clears it.
func (l *Loop) SetQualityFloorForTab(tabID, floor string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !qualityFloors[floor] {
		return
	}
	if l.Floors == nil {
		l.Floors = map[string]string{}
	}
	if floor == "" {
		delete(l.Floors, tabID)
		return
	}
	l.Floors[tabID] = floor
}

// QualityFloorForTab returns the current floor ("" = off).
func (l *Loop) QualityFloorForTab(tabID string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Floors[tabID]
}

// qualityFloorPrefix returns the system prefix for the tab's floor ("" = none).
func (l *Loop) qualityFloorPrefix(tabID string) string {
	if l.QualityFloorForTab(tabID) == QualityFloorDelivery {
		return deliveryPrefix
	}
	return ""
}