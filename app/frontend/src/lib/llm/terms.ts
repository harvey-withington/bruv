// What each CLI provider's terms said about running its plan from another
// program unattended, as checked for this release (decision 0011). Each
// line is dated to the check and never stated as lasting: terms change,
// and BRUV can't know when. Keyed by UNCLI's provider id; a provider with
// no line has nothing recorded, which is not the same as allowed.

/** Locale keys of the providers' dated lines, by UNCLI provider id. */
export const PROVIDER_TERMS: Readonly<Record<string, string>> = {
  antigravity: 'agents.engine.terms.antigravity',
  claude: 'agents.engine.terms.claude',
}

/** The locale keys of every provider's line, in a stable order. */
export function providerTermsKeys(): string[] {
  return Object.entries(PROVIDER_TERMS)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([, key]) => key)
}
