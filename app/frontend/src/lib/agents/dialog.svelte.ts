// Which of the agent screens are on show: the Agents page (1.0's, in the
// board's place until a project or the Inbox is chosen), and whether the
// card being opened is to show its agent. Opening an agent from the page
// opens its card on the card's Agent tab, over the page.
class AgentScreens {
  overview = $state(false)
  /** The card on its way is to open on its Agent tab; the card dialog takes it from here. */
  card = $state(false)

  openOverview(): void {
    this.overview = true
  }

  /** Opens the card on its agent; the page stays behind it. */
  openCard(): void {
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
