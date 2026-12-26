/**
 * Regression checks for course/lesson schedule_time helpers (run: npx tsx scripts/verify-schedule-time.ts).
 */
import {
  hhmmToScheduleTime,
  parseScheduleDateLocal,
  scheduleTimeToHHMM,
  toScheduleDateYMD,
} from "../lib/helpers";

function assert(cond: boolean, msg: string): void {
  if (!cond) throw new Error(`FAIL: ${msg}`);
}

assert(scheduleTimeToHHMM(null) === "", "null -> empty");
assert(scheduleTimeToHHMM("") === "", "empty -> empty");
assert(scheduleTimeToHHMM("10:05 AM") === "10:05", "12h AM");
assert(scheduleTimeToHHMM("10:05 PM") === "22:05", "12h PM");
assert(scheduleTimeToHHMM("12:00 AM") === "00:00", "midnight");
assert(scheduleTimeToHHMM("12:30 PM") === "12:30", "noon+30");
assert(scheduleTimeToHHMM("10:05:30") === "10:05", "DB HH:MM:SS");

assert(hhmmToScheduleTime("10:05") === "10:05 AM", "input -> AM");
assert(hhmmToScheduleTime("22:05") === "10:05 PM", "input -> PM");
assert(hhmmToScheduleTime("00:30") === "12:30 AM", "00:30 -> 12:30 AM");
assert(hhmmToScheduleTime("12:00") === "12:00 PM", "12:00 -> noon");

assert(toScheduleDateYMD("2026-09-04") === "2026-09-04", "plain date");
assert(
  toScheduleDateYMD("2026-09-04T00:00:00+06:00") === "2026-09-04",
  "RFC3339 +06 stays on calendar day"
);
assert(
  toScheduleDateYMD("2026-09-04T00:00:00Z") === "2026-09-04",
  "RFC3339 Z stays on calendar day"
);
assert(
  toScheduleDateYMD("2026-09-04 00:00:00 +0600 +06") === "2026-09-04",
  "driver datetime string"
);
assert(toScheduleDateYMD(null) === null, "null date");
const local = parseScheduleDateLocal("2026-09-04T00:00:00+06:00");
assert(local?.getFullYear() === 2026, "local year");
assert(local?.getMonth() === 8, "local month");
assert(local?.getDate() === 4, "local day");

console.log("verify-schedule-time: OK");
