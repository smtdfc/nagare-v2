export async function getAuthStatus() {
  const token = await window.__nagareUIBindings?.kv.get("nagare:token")!;
  if (typeof token !== "string") {
    return false;
  } else {
    if (token.trim().length === 0) return false;

    return true;
  }
}
