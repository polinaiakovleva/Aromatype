// Window event names shared across the TMA and web builds. Kept here (not in
// a web-only context module) so shared pages like AromaTypeSurvey.tsx can
// dispatch them without importing web-only context code.

/** Dispatched after a successful aroma-type survey submission. The web app's
 *  AromaTypeContext listens for this to refresh its cached result; the TMA
 *  build has no listener, so dispatching it there is a harmless no-op. */
export const AROMA_TYPE_UPDATED_EVENT = 'aroma-type:updated'
