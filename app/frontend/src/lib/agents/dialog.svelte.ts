// Which of the agent screens are open: the overview of every agent in the
// vault, and whether the card being opened is to show its agent. Opening
// an agent from the overview opens its card on the card's Agent tab.
class AgentScreens {
  overview = $state(false)
  /** The card on its way is to open on its Agent tab; the card dialog takes it from here. */
  card = $state(false)

  openOverview(): void {
    this.overview = true
  }

  /** Opens the card on its agent; the overview makes way for it. */
  openCard(): void {
    this.overview = false
    this.card = true
  }

  closeOverview(): void {
    this.overview = false
  }

  closeCard(): void {
    this.card = false
  }
}

export const agentScreens = new AgentScreens()
