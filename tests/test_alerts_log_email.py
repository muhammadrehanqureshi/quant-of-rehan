"""Owner order 2026-12-27: the daily ALERTS LOG record email.

The relay keeps the current day's complete ALERTS LOG (every measured relay
increment of 20,000 shares or more inside a regular-session band), the Actions
job emails it at 15:35 PKT Monday to Thursday and 16:35 PKT Friday, and the
stored log is deleted only after the email is delivered.
"""

from __future__ import annotations

import io
import sys
import unittest
from contextlib import redirect_stdout
from datetime import date
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from scripts import alerts_log_email as alerts  # noqa: E402

MONDAY = date(2026, 11, 16)
FRIDAY = date(2026, 11, 20)
HOLIDAY = date(2026, 12, 25)


def record(day: date = MONDAY, **overrides) -> dict:
    row = {
        "day": day.isoformat(),
        "at": f"{day.isoformat()}T04:32:05+00:00",
        "tick": "09:32:05",
        "symbol": "OGDC",
        "side": "B",
        "shares": 25_000,
        "price": 123.45,
        "change_pct": 1.25,
        "rule": "at_ask",
        "net": 25_000,
    }
    row.update(overrides)
    return row


class WorkerContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.source = (ROOT / "cloud" / "worker.js").read_text(encoding="utf-8")

    def test_the_worker_captures_every_20k_measured_increment(self):
        self.assertIn("const ALERT_LOG_SHARES = 20_000;", self.source)
        self.assertIn("const ALERT_LOG_FLUSH_MS = 10 * 1000;", self.source)
        self.assertIn("const ALERT_LOG_ROWS_PER_DAY = 2500;", self.source)
        self.assertIn("function alertLogFrom(quote, measured)", self.source)
        self.assertIn("await this.recordAlertLog(quote, measured);", self.source)
        start = self.source.index("function alertLogFrom(quote, measured)")
        body = self.source[start:start + 2300]
        self.assertIn("const shares = Math.round(Number(measured.delta));", body)
        self.assertIn("shares < ALERT_LOG_SHARES", body)
        self.assertIn('measured.side !== "B" && measured.side !== "S"', body)
        self.assertIn("for (const band of bandsFor(k))", body)
        self.assertIn("second >= open && second <= close", body)
        for field in ("symbol:", "side:", "shares,", "price,", "change_pct:",
                      "rule:", "net: buy - sell", "tick:", "at:", "day:"):
            self.assertIn(field, body, field)

    def test_the_day_is_stored_under_one_key_and_gated_by_admin(self):
        self.assertIn('"ALERT:" + day', self.source)
        self.assertIn("this.alertLogDay", self.source)
        self.assertIn("async readAlertLog(day)", self.source)
        self.assertIn("async deleteAlertLog(day)", self.source)
        wrapper = self.source[self.source.index('path === "/alerts-log"'):]
        wrapper = wrapper[:wrapper.index('if (request.method === "GET" && path === "/dashboard")')]
        self.assertIn("if (!adminOk(request, env)) {", wrapper)
        self.assertIn('request.method === "DELETE"', self.source)
        hub = self.source[self.source.index("export class QuoteHub"):]
        self.assertIn('url.pathname === "/alerts-log"', hub)
        self.assertIn('if (request.method === "DELETE" && url.pathname === "/alerts-log")',
                      hub)
        self.assertIn("await this.deleteAlertLog(day);", hub)


class WindowAndFormatTest(unittest.TestCase):
    def test_monday_to_thursday_window_is_strict(self):
        for tick in ("09:32:00", "12:00:00", "15:30:00"):
            self.assertTrue(alerts.record_in_window(record(tick=tick), MONDAY), tick)
        for tick in ("09:31:59", "15:30:01", "09:15:00", "15:45:00"):
            self.assertFalse(alerts.record_in_window(record(tick=tick), MONDAY), tick)

    def test_friday_keeps_both_regular_bands(self):
        for tick in ("09:17:00", "12:00:00", "14:32:00", "16:30:00"):
            self.assertTrue(
                alerts.record_in_window(record(FRIDAY, tick=tick), FRIDAY), tick)
        for tick in ("09:16:59", "12:00:01", "14:31:59", "16:30:01", "16:45:00"):
            self.assertFalse(
                alerts.record_in_window(record(FRIDAY, tick=tick), FRIDAY), tick)

    def test_a_record_from_another_day_is_dropped(self):
        self.assertFalse(alerts.record_in_window(record(FRIDAY), MONDAY))

    def test_the_email_carries_every_log_column(self):
        rows = [
            record(),
            record(symbol="PPL", side="S", shares=30_000, price=9.5,
                   change_pct=-0.5, rule="tick_down", net=-30_000),
        ]
        text = alerts.format_email(MONDAY, rows)
        self.assertIn("ALERTS LOG - 2026-11-16 (Monday)", text)
        self.assertIn("Session window: 09:32-15:30 PKT", text)
        self.assertIn("Records: 2", text)
        self.assertIn("20,000 shares", text)
        for column in ("Time", "Side", "Rule", "Shares", "Symbol", "Price",
                       "Change", "Net Delta"):
            self.assertIn(column, text)
        self.assertIn("09:32:05", text)
        self.assertIn("BUY", text)
        self.assertIn("AT ASK", text)
        self.assertIn("25,000", text)
        self.assertIn("OGDC", text)
        self.assertIn("123.45", text)
        self.assertIn("+1.25%", text)
        self.assertIn("+25,000", text)
        self.assertIn("SELL", text)
        self.assertIn("TICK DOWN", text)
        self.assertIn("-30,000", text)

    def test_empty_day_still_sends_a_complete_empty_record(self):
        text = alerts.format_email(FRIDAY, [])
        self.assertIn("Session window: 09:17-12:00 and 14:32-16:30 PKT", text)
        self.assertIn("Records: 0", text)
        self.assertIn("No alerts were recorded in this window.", text)


class DeliveryOrderTest(unittest.TestCase):
    def test_email_is_sent_before_the_log_is_deleted(self):
        events: list[str] = []

        def fake_send(text: str, marker: str) -> bool:
            events.append("send:" + marker)
            self.assertIn("ALERTS LOG - 2026-11-16", text)
            return True

        def fake_delete(base: str, token: str, day: date) -> int:
            events.append("delete:" + day.isoformat())
            return 1

        with mock.patch.object(alerts, "admin_token", return_value="token"), \
             mock.patch.object(alerts, "relay_url", return_value="https://relay"), \
             mock.patch.object(alerts, "fetch_alert_log",
                               return_value=[record()]), \
             mock.patch.object(alerts.owner_email, "send",
                               side_effect=fake_send), \
             mock.patch.object(alerts, "delete_alert_log",
                               side_effect=fake_delete):
            result = alerts.main(["--day", "2026-11-16"])
        self.assertEqual(result, 0)
        self.assertEqual(events, ["send:alerts-log:2026-11-16",
                                  "delete:2026-11-16"])

    def test_failed_send_keeps_the_stored_log(self):
        with mock.patch.object(alerts, "admin_token", return_value="token"), \
             mock.patch.object(alerts, "relay_url", return_value="https://relay"), \
             mock.patch.object(alerts, "fetch_alert_log",
                               return_value=[record()]), \
             mock.patch.object(alerts.owner_email, "send",
                               side_effect=RuntimeError("no inbox")), \
             mock.patch.object(alerts, "delete_alert_log") as delete:
            result = alerts.main(["--day", "2026-11-16"])
        self.assertEqual(result, 1)
        delete.assert_not_called()

    def test_a_failed_fetch_deletes_nothing(self):
        with mock.patch.object(alerts, "admin_token", return_value="token"), \
             mock.patch.object(alerts, "relay_url", return_value="https://relay"), \
             mock.patch.object(alerts, "fetch_alert_log",
                               side_effect=RuntimeError("relay down")), \
             mock.patch.object(alerts.owner_email, "send") as send, \
             mock.patch.object(alerts, "delete_alert_log") as delete:
            result = alerts.main(["--day", "2026-11-16"])
        self.assertEqual(result, 1)
        send.assert_not_called()
        delete.assert_not_called()

    def test_already_delivered_marker_still_cleans_up_the_stored_log(self):
        with mock.patch.object(alerts, "admin_token", return_value="token"), \
             mock.patch.object(alerts, "relay_url", return_value="https://relay"), \
             mock.patch.object(alerts, "fetch_alert_log",
                               return_value=[record()]), \
             mock.patch.object(alerts.owner_email, "send",
                               return_value=False), \
             mock.patch.object(alerts, "delete_alert_log",
                               return_value=1) as delete:
            result = alerts.main(["--day", "2026-11-16"])
        self.assertEqual(result, 0)
        delete.assert_called_once()

    def test_dry_run_sends_and_deletes_nothing(self):
        out = io.StringIO()
        with mock.patch.object(alerts, "admin_token", return_value="token"), \
             mock.patch.object(alerts, "relay_url", return_value="https://relay"), \
             mock.patch.object(alerts, "fetch_alert_log",
                               return_value=[record()]), \
             mock.patch.object(alerts.owner_email, "send") as send, \
             mock.patch.object(alerts, "delete_alert_log") as delete, \
             redirect_stdout(out):
            result = alerts.main(["--day", "2026-11-16", "--dry-run"])
        self.assertEqual(result, 0)
        self.assertIn("ALERTS LOG - 2026-11-16", out.getvalue())
        send.assert_not_called()
        delete.assert_not_called()

    def test_a_holiday_sends_nothing(self):
        with mock.patch.object(alerts, "fetch_alert_log") as fetch, \
             mock.patch.object(alerts.owner_email, "send") as send, \
             mock.patch.object(alerts, "delete_alert_log") as delete:
            result = alerts.main(["--day", "2026-12-25"])
        self.assertEqual(result, 0)
        fetch.assert_not_called()
        send.assert_not_called()
        delete.assert_not_called()


class WorkflowContractTest(unittest.TestCase):
    def test_the_workflow_runs_at_both_owner_times(self):
        text = (ROOT / ".github" / "workflows" /
                "alerts-log-email.yml").read_text(encoding="utf-8")
        self.assertIn('cron: "35 10 * * 1-4"', text)
        self.assertIn('cron: "35 11 * * 5"', text)
        self.assertIn("python scripts/alerts_log_email.py", text)
        self.assertIn("RELAY_ADMIN_TOKEN: ${{ secrets.RELAY_ADMIN_TOKEN }}", text)
        self.assertIn("issues: write", text)
        self.assertIn("GH_TOKEN: ${{ github.token }}", text)

    def test_the_relay_dispatches_the_email_punctually(self):
        worker = (ROOT / "cloud" / "worker.js").read_text(encoding="utf-8")
        self.assertIn(
            'const ALERT_EMAIL_WORKFLOW_FILE = "alerts-log-email.yml";', worker)
        self.assertIn("function alertEmailEdgeMinutes(k) {", worker)
        self.assertIn(
            "return k.getUTCDay() === 5 ? 16 * 60 + 35 : 15 * 60 + 35;",
            worker)
        self.assertIn("async function dispatchAlertsEmail(env, now) {", worker)
        self.assertIn("ALERT:EMAIL:${dayStamp(k)}", worker)
        self.assertIn('kvPut(env, "ALERT:EMAIL:LAST"', worker)
        self.assertIn("last_alert_email_dispatch: lastAlertEmailDispatch,",
                      worker)
        scheduled = worker[
            worker.index("async scheduled(controller, env, ctx)"):]
        self.assertIn("ctx.waitUntil(dispatchAlertsEmail(env, now));",
                      scheduled[:2600])

    def test_the_manual_dry_run_is_safe(self):
        text = (ROOT / ".github" / "workflows" /
                "alerts-log-email.yml").read_text(encoding="utf-8")
        self.assertIn("dry_run:", text)
        self.assertIn('ARGS="--dry-run"', text)
        self.assertIn("python scripts/alerts_log_email.py $ARGS", text)


if __name__ == "__main__":
    unittest.main()
