// Remembers the keyword a signed-out visitor asked for, across signing in.
// sessionStorage also survives the trip to a single sign-on provider and back.
const KEY = "slash.returnPath";
const MAX_AGE_MS = 10 * 60 * 1000;

export const saveReturnPath = (path: string): void => {
  try {
    sessionStorage.setItem(KEY, JSON.stringify({ path, at: Date.now() }));
  } catch (error) {
    console.error("failed to save return path", error);
  }
};

// takeReturnPath returns where to go after signing in, and forgets it.
export const takeReturnPath = (): string => {
  try {
    const saved = JSON.parse(sessionStorage.getItem(KEY) || "null");
    sessionStorage.removeItem(KEY);
    // Only keyword paths are accepted, so this can never lead to another site.
    if (saved && typeof saved.path === "string" && saved.path.startsWith("/s/") && Date.now() - saved.at < MAX_AGE_MS) {
      return saved.path;
    }
  } catch (error) {
    console.error("failed to read return path", error);
  }
  return "/";
};
