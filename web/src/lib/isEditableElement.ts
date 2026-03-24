export function isEditableElement(element: Element | null): boolean {
  if (element instanceof HTMLTextAreaElement) {
    return true;
  }
  if (element instanceof HTMLInputElement) {
    return true;
  }
  if (element instanceof HTMLSelectElement) {
    return true;
  }
  if (
    element instanceof HTMLElement &&
    (element.isContentEditable || element.getAttribute("contenteditable") === "true")
  ) {
    return true;
  }
  return false;
}
