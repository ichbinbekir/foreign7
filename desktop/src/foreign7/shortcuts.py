"""Global shortcuts through KDE's KGlobalAccel service (works on Wayland).

Registered shortcuts show up in System Settings → Keyboard → Shortcuts under
"Foreign7", where the user can rebind them. KGlobalAccel remembers the user's
choice; the keys given here are only the defaults.
"""

from __future__ import annotations

import threading

from jeepney import DBusAddress, MatchRule, message_bus, new_method_call
from jeepney.io.blocking import open_dbus_connection
from PySide6.QtCore import QObject, Qt, Signal

COMPONENT = "foreign7"
COMPONENT_NAME = "Foreign7"

# Flags understood by kglobalacceld (KGlobalAccelPrivate's setter flags).
_SET_PRESENT = 0x2
_IS_DEFAULT = 0x8

_ACCEL = DBusAddress(
  "/kglobalaccel", bus_name="org.kde.kglobalaccel", interface="org.kde.KGlobalAccel"
)

_MODIFIERS = {
  "meta": Qt.KeyboardModifier.MetaModifier,
  "ctrl": Qt.KeyboardModifier.ControlModifier,
  "alt": Qt.KeyboardModifier.AltModifier,
  "shift": Qt.KeyboardModifier.ShiftModifier,
}


def key_code(spec: str) -> int:
  """'Meta+S' -> Qt key code int as KGlobalAccel expects it."""
  *mods, key = spec.split("+")
  code = getattr(Qt.Key, f"Key_{key.upper() if len(key) == 1 else key}").value
  for m in mods:
    code |= _MODIFIERS[m.lower()].value
  return code


class GlobalShortcuts(QObject):
  """Registers actions with KGlobalAccel and emits `activated(action_id)`."""

  activated = Signal(str)

  def __init__(self, parent: QObject | None = None):
    super().__init__(parent)
    self._conn = open_dbus_connection(bus="SESSION")
    self._listener: threading.Thread | None = None

  def register(self, action_id: str, friendly_name: str, default_keys: str) -> str:
    """Register an action; returns the shortcut actually active (may be user-changed)."""
    ids = [COMPONENT, action_id, COMPONENT_NAME, friendly_name]
    key = key_code(default_keys)
    self._call("doRegister", "as", (ids,))
    self._call("setShortcut", "asaiu", (ids, [key], _SET_PRESENT | _IS_DEFAULT))
    # Without NoAutoloading the daemon keeps a user-chosen key and returns it.
    active = self._call("setShortcut", "asaiu", (ids, [key], _SET_PRESENT))[0]
    return ", ".join(_describe(k) for k in active) or "(none)"

  def start(self) -> None:
    """Start listening for presses in a background thread."""
    if self._listener is None:
      self._listener = threading.Thread(target=self._listen, daemon=True)
      self._listener.start()

  def _call(self, method: str, signature: str, args: tuple):
    msg = new_method_call(_ACCEL, method, signature, args)
    return self._conn.send_and_get_reply(msg, timeout=5).body

  def _listen(self) -> None:
    conn = open_dbus_connection(bus="SESSION")
    rule = MatchRule(
      type="signal",
      interface="org.kde.kglobalaccel.Component",
      member="globalShortcutPressed",
      path=f"/component/{COMPONENT}",
    )
    conn.send_and_get_reply(message_bus.AddMatch(rule))
    with conn.filter(rule) as queue:
      while True:
        msg = conn.recv_until_filtered(queue)
        component, action, _timestamp = msg.body
        if component == COMPONENT:
          # Signal emission from a non-Qt thread is queued to the GUI thread.
          self.activated.emit(action)


def _describe(code: int) -> str:
  parts = [name.title() for name, m in _MODIFIERS.items() if code & m.value]
  key = code & ~sum(m.value for m in _MODIFIERS.values())
  try:
    parts.append(Qt.Key(key).name.removeprefix("Key_"))
  except ValueError:
    parts.append(hex(key))
  return "+".join(parts)
