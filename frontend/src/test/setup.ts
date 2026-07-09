import '@testing-library/jest-dom'

// jsdom doesn't implement scrollIntoView; several pages call it on focus.
if (!Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = () => {}
}
