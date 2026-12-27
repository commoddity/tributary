#!/bin/sh
# Reports the tunnel's forwarded-port state for the container health check.
#
# Two different failures look the same from the far side: the ssh client died,
# or it is alive but the forward never bound (a stale session holding the port,
# or GatewayPorts refusing the address). The far side cannot tell them apart, so
# this script answers from the near side and exits with a distinct code for each:
#   0 the client is running and the port is bound
#   2 no ssh client process
#   3 the client is running and the port is not bound
set -eu

port="${SSH_TUNNEL_PORT:?SSH_TUNNEL_PORT is required}"
remote="${SSH_REMOTE_USER:?SSH_REMOTE_USER is required}@${SSH_REMOTE_HOST:?SSH_REMOTE_HOST is required}"
remote_port="${SSH_REMOTE_PORT:-22}"
key="${SSH_KEY_FILE:-/id_rsa}"
known_hosts="${SSH_KNOWN_HOSTS_FILE:-/known_hosts}"

if ! pgrep -f 'autossh|ssh -' >/dev/null 2>&1; then
  echo "tunnel: no ssh client process" >&2
  exit 2
fi

if ! ssh -i "${key}" -p "${remote_port}" \
  -o BatchMode=yes -o ConnectTimeout=5 \
  -o UserKnownHostsFile="${known_hosts}" -o StrictHostKeyChecking=accept-new \
  "${remote}" "ss -tln" 2>/dev/null | grep -q "[:.]${port} "; then
  echo "tunnel: client running, forward on port ${port} is not bound" >&2
  exit 3
fi

echo "tunnel: forward on port ${port} is bound"
