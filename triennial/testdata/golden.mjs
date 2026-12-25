// Brings in the data of the TypeScript @hebcal/triennial and records its
// answers. "make sync" runs both.
//
//   node golden.mjs <@hebcal/triennial package> data > triennial.json
//   node golden.mjs <@hebcal/triennial package> haft > triennial-haft.json
//   node golden.mjs <@hebcal/triennial package> golden <year>... > golden.jsonl
//
// The package is an installed copy from npm, with its dependencies. A year is
// a Hebrew year or a range, 5745-5800. Each golden line is one Shabbat's
// reading.
import path from 'node:path';
import {createRequire} from 'node:module';
import {pathToFileURL} from 'node:url';

const [dir, what, ...years] = process.argv.slice(2);
const root = path.resolve(dir);
const load = file => import(pathToFileURL(file).href);
const require = createRequire(path.join(root, 'dist/esm/index.js'));

// One portion to a line, so that a change is a readable diff.
const print = data => {
  const lines = Object.entries(data).map(([k, v]) => `${JSON.stringify(k)}: ${JSON.stringify(v)}`);
  console.log(`{\n${lines.join(',\n')}\n}`);
};

if (what === 'data') {
  const {default: data} = await load(path.join(root, 'dist/esm/triennial.json.js'));
  print(data);
} else if (what === 'haft') {
  // Every Haftarah becomes a list of passages, with its verses counted: a few
  // passages divide a verse ("9:5a"), which the Go package does not count.
  const {default: data} = await load(path.join(root, 'dist/esm/triennial-haft.json.js'));
  const {cloneHaftara} = await load(require.resolve('@hebcal/leyning/dist/esm/clone'));
  for (const years of Object.values(data)) {
    for (const [year, haft] of Object.entries(years)) {
      years[year] = [cloneHaftara(haft)].flat();
    }
  }
  print(data);
} else {
  // Its own @hebcal/core, or the events it is given are not Events to it.
  const {calendar} = await load(path.join(path.dirname(require.resolve('@hebcal/core/dist/esm/event')), 'index.js'));
  const {getTriennialForParshaHaShavua} = await load(path.join(root, 'dist/esm/index.js'));
  for (const arg of years) {
    const [from, to = from] = arg.split('-').map(Number);
    for (let year = from; year <= to; year++) {
      for (const il of [false, true]) {
        for (const ev of calendar({year, isHebrewYear: true, il, sedrot: true, noHolidays: true})) {
          const {aliyot, yearNum, haft, haftara} = getTriennialForParshaHaShavua(ev, il);
          const out = {};
          for (const [num, a] of Object.entries(aliyot)) {
            out[num] = {k: a.k, b: a.b, e: a.e, v: a.v, p: a.p, reason: a.reason, note: a.note};
          }
          console.log(JSON.stringify({abs: ev.getDate().abs(), il, parsha: ev.p.parsha, aliyot: out,
            year: yearNum + 1, haft: haft && [haft].flat(), haftara}));
        }
      }
    }
  }
}
