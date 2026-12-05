// The card types a category takes, as 1.0's project settings show them:
// a box per type, all ticked when the category takes any. An empty list
// means any type, so ticking every box (or unticking the last) is any.

/** Whether a type's box is ticked: the category takes it, or takes any type. */
export function takesType(accepted: readonly string[], typeId: string): boolean {
  return accepted.length === 0 || accepted.includes(typeId)
}

/**
 * The types a category takes once one box is ticked or unticked, in the
 * order the types are listed; empty when that leaves every type, or none.
 */
export function toggleType(typeIds: readonly string[], accepted: readonly string[], typeId: string): string[] {
  const on = !takesType(accepted, typeId)
  const next = typeIds.filter((id) => (id === typeId ? on : takesType(accepted, id)))
  return next.length === typeIds.length ? [] : next
}
