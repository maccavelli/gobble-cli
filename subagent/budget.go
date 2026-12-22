package subagent

// CheckBudget is R152's check at a spawn (0076-MADR A8): with limit, the
// root's subagents.budget in US dollars, above zero, a spawn is refused once
// cost, the root's rolled-up minion cost plus its running minions' last
// reported cost, reaches it. unpriced is how many of those minions ran on an
// unpriced model, whose cost is unknown and not in cost; the refusal names
// them. A limit of zero or less is off.
func CheckBudget(limit, cost float64, unpriced int) error {
	if limit <= 0 || cost < limit {
		return nil
	}
	if unpriced > 0 {
		return refusef("Minion budget ($%.2f) reached: this session's minions have cost $%.2f, and %d more ran on an unpriced model, not counted. Do the task yourself.",
			limit, cost, unpriced)
	}
	return refusef("Minion budget ($%.2f) reached: this session's minions have cost $%.2f. Do the task yourself.", limit, cost)
}
