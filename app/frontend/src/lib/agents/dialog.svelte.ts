// Which of the agent screens are open: the overview of every agent in the
// vault, and the agent of the open card. Opening an agent from the
// overview opens its card with the agent over it.
class AgentScreens {
  overview = $state(false)
  card = $state(false)

  openOverview(): void {
    this.overview = true
  }

  /** Shows the open card's agent; the overview makes way for it. */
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
