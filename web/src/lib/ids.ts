export function generateShortId(existingIds: Set<string>): string {
  const maxAttempts = 10;

  for (let attempt = 0; attempt < maxAttempts; attempt += 1) {
    const bytes = new Uint8Array(3);
    crypto.getRandomValues(bytes);
    const id = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
    if (!existingIds.has(id)) {
      return id;
    }
  }

  throw new Error("failed to generate unique short ID after 10 attempts");
}
