// Writes what @hebcal/leyning answers, one JSON record a line, for
// golden_test.go to compare this module with. "make sync" runs it.
//
//   node testdata/golden.mjs <hebcal-leyning checkout, built> <year> [<year>...]
//
// A year is a Hebrew year or a range, 5700-5800. The shapes that differ on
// purpose are converted here: a Haftarah is always a list, and so are a
// portion's numbers and a Haftarah of consolation's.
import path from 'node:path';
import {pathToFileURL} from 'node:url';
import fs from 'node:fs';

const [dir, ...years] = process.argv.slice(2);
const root = path.resolve(dir);
const load = file => import(pathToFileURL(path.join(root, file)).href);
const ley = await load('dist/esm/index.js');
const core = await load('node_modules/@hebcal/core/dist/esm/index.js');
const {HDate} = core;

const list = x => (x === undefined ? undefined : Array.isArray(x) ? x : [x]);

function convert(r) {
  if (!r) {
    return null;
  }
  const out = {
    ...r,
    parshaNum: list(r.parshaNum),
    haft: list(r.haft),
    seph: list(r.seph),
    chabad: list(r.chabad),
  };
  if (r.consolation !== undefined) {
    out.consolation = String(r.consolation).split(',').map(Number);
  }
  return out;
}

const out = [];
const write = rec => out.push(JSON.stringify(rec));

for (const parsha of Object.keys(JSON.parse(
  fs.readFileSync(path.join(root, 'src/aliyot.json'), 'utf8')))) {
  write({fn: 'parsha', key: parsha, reading: convert(ley.getLeyningForParsha(parsha))});
}
for (const key of Object.keys(JSON.parse(
  fs.readFileSync(path.join(root, 'src/holiday-readings.json'), 'utf8')))) {
  for (const il of [false, true]) {
    for (const day of key === 'Sukkot Shabbat Chol ha-Moed' ? [0, 1, 2, 3, 4, 5] : [0]) {
      write({fn: 'key', key, il, day,
        reading: convert(ley.getLeyningForHolidayKey(key, day || undefined, il))});
    }
  }
}
for (const arg of years) {
  const [from, to = from] = arg.split('-').map(Number);
  const start = new HDate(1, 'Tishrei', from).abs();
  const end = new HDate(1, 'Tishrei', to + 1).abs();
  for (const il of [false, true]) {
    for (let abs = start; abs < end; abs++) {
      const hd = new HDate(abs);
      const readings = ley.getLeyningOnDate(hd, il, true);
      if (readings.length) {
        write({fn: 'date', abs, il, readings: readings.map(convert)});
      }
      for (const ev of core.getHolidaysOnDate(hd, il) ?? []) {
        const reading = ley.getLeyningForHoliday(ev, il);
        // The date record has the reading itself.
        write({fn: 'event', abs, il, desc: ev.getDesc(), key: reading?.name.en ?? ''});
      }
    }
  }
}
process.stdout.write(out.join('\n') + '\n');
