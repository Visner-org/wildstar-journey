"""Who may ask. A web page you happen to have open must not be able to read this page or add notes to it.

- The address asked for must be this computer's name without dots (localhost), an IP address, or a name from
  the "hosts" setting. Otherwise another site could point its own name here and read along (DNS rebinding).
- A post must not come from another site's page (cross-site posts).
"""
import ipaddress
from urllib.parse import urlsplit


def host_name(host):
    """A Host header without its port, or "" when it makes no sense."""
    host = host.strip().lower()
    try:
        parts = urlsplit("//" + host)
        port_ok = parts.port is None or parts.port > 0
    except ValueError:
        return ""
    name = parts.hostname or ""
    if not port_ok or parts.netloc != host or "@" in host or any(c.isspace() for c in host):
        return ""
    return name


def is_ip(name):
    try:
        ipaddress.ip_address(name)
        return True
    except ValueError:
        return False


def allowed(name, hosts):
    """hosts: names as they are, or ".example.org" for every name under it."""
    if not name:
        return False
    if "." not in name or is_ip(name):
        return True
    return any(name.endswith(h) if h.startswith(".") else name == h for h in hosts)


def refused(headers, hosts, post=False):
    host = (headers.get("Host") or "").strip().lower()
    if not allowed(host_name(host), hosts):
        return True
    if not post:
        return False
    if headers.get("Sec-Fetch-Site") in ("cross-site", "same-site"):
        return True
    origin = (headers.get("Origin") or "").strip().lower()
    if not origin:
        return False   # not a browser
    try:
        parts = urlsplit(origin)
    except ValueError:
        return True
    return parts.scheme not in ("http", "https") or parts.netloc != host


def body_length(headers, limit):
    """Content-Length: 0 when missing or odd, -1 when it's over the limit."""
    try:
        n = int(headers.get("Content-Length") or 0)
    except ValueError:
        return 0
    return -1 if n > limit else max(n, 0)
