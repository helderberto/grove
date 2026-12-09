export function navigate(href: string) {
  const url = new URL(href, location.href);
  if (url.pathname === location.pathname) {
    location.hash = url.hash;
    return;
  }
  location.assign(href);
}
