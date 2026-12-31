export const HOURS = [["Sunday", "11:00 AM", "7:00 PM", 11, 19], ["Monday", "10:00 AM", "9:00 PM", 10, 21], ["Tuesday", "10:00 AM", "9:00 PM", 10, 21],
  ["Wednesday", "10:00 AM", "9:00 PM", 10, 21], ["Thursday", "10:00 AM", "9:00 PM", 10, 21], ["Friday", "10:00 AM", "9:00 PM", 10, 21], ["Saturday", "10:00 AM", "9:00 PM", 10, 21]];
export const PHONE = "(240) 992-9502", EMAIL = "info@vartiqueworld.com";

function nowNY() {
  const f = new Intl.DateTimeFormat("en-US", { timeZone: "America/New_York", weekday: "long", hour: "numeric", minute: "numeric", hour12: false }).formatToParts(new Date());
  const g = (t) => f.find((p) => p.type === t).value;
  return { day: g("weekday"), h: (+g("hour") % 24) + (+g("minute")) / 60 };
}
export function storeStatus() {
  const n = nowNY(), i = HOURS.findIndex((d) => d[0] === n.day), d = HOURS[i];
  const open = n.h >= d[3] && n.h < d[4];
  const today = open ? `Until ${d[2]} today · upper level` : (n.h < d[3] ? `Opens ${d[1]} today` : `Opens ${HOURS[(i + 1) % 7][1]} ${HOURS[(i + 1) % 7][0]}`);
  return { open, i, today };
}
