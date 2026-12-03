"""Owner order 2026-12-03: a dead band must never block its own replacement.

Measured 2026-12-03: the 08:13 band's recorder stopped pushing frames at
09:29:11 and the band process stayed "in progress" holding the
`intraday-session` concurrency group. Every ten-minute failsafe fire therefore
printed "a band job is already running" and returned, so a dispatch could never
start and the day stayed half-scanned until the owner noticed by hand. The fix
is law here: when the relay says the feed is dead, the running band is the dead
one, so it is cancelled before the fresh band is dispatched.
"""

from __future__ import annotations

import importlib.util
import os
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]


def load_failsafe_script():
    spec = importlib.util.spec_from_file_location(
        "session_failsafe_script", ROOT / "scripts" / "session_failsafe.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class DeadBandIsReplacedTest(unittest.TestCase):

    def setUp(self) -> None:
        self.script = load_failsafe_script()
        self.calls: list[tuple[str, str]] = []
        env = {
            "GITHUB_ACTIONS": "true",
            "GITHUB_TOKEN": "token",
            "GITHUB_REPOSITORY": "owner/repo",
        }
        patcher = mock.patch.dict(os.environ, env)
        patcher.start()
        self.addCleanup(patcher.stop)
        stale = mock.Mock(dispatch=True,
                          reason="the newest frame is 600 s old inside MARKET",
                          alert=False)
        for name, value in (
            ("read", lambda path: {}),
            ("band_running", lambda token, repo: True),
            ("running_band_runs", lambda token, repo: [111, 222]),
            ("cancel_band", self._cancel),
            ("api", self._api),
            ("notify", lambda text: None),
        ):
            patcher = mock.patch.object(self.script, name, value)
            patcher.start()
            self.addCleanup(patcher.stop)
        patcher = mock.patch.object(self.script.failsafe, "decide",
                                    return_value=stale)
        patcher.start()
        self.addCleanup(patcher.stop)

    def _cancel(self, token: str, repo: str, run_id: int) -> bool:
        self.calls.append(("cancel", str(run_id)))
        return True

    def _api(self, token: str, method: str, path: str, body=None):
        self.calls.append((method, path.rsplit("/", 1)[-1]))
        return {}

    def test_the_dead_band_is_cancelled_before_the_new_one_dispatched(self):
        code = self.script.main([])
        self.assertEqual(code, 0)
        self.assertIn(("cancel", "111"), self.calls)
        self.assertIn(("cancel", "222"), self.calls)
        orders = [path for _, path in self.calls]
        self.assertIn("dispatches", orders,
                      "the fresh band must be dispatched after the cancel")
        self.assertLess(self.calls.index(("cancel", "111")),
                        [i for i, c in enumerate(self.calls)
                         if c[1] == "dispatches"][0])

    def test_a_band_that_cannot_be_cancelled_is_reported_not_hidden(self):
        with mock.patch.object(self.script, "cancel_band",
                               return_value=False):
            code = self.script.main([])
        self.assertEqual(code, 1)
        self.assertNotIn(("POST", "dispatches"), self.calls)


if __name__ == "__main__":
    unittest.main()
