// CPU time and memory of a process and all its descendants, from /proc.
// Electron runs a main, a GPU, a renderer and utility processes; the
// benchmark counts them all.
const fs = require('fs');

const CLK_TCK = 100; // jiffies per second on Linux x86_64

function read(path) {
  try {
    return fs.readFileSync(path, 'utf8');
  } catch {
    return '';
  }
}

// Children are listed per thread, so every thread's list is read.
function children(pid) {
  let tids;
  try {
    tids = fs.readdirSync(`/proc/${pid}/task`);
  } catch {
    return [];
  }
  const out = [];
  for (const tid of tids) {
    for (const c of read(`/proc/${pid}/task/${tid}/children`).split(' ')) if (c.trim()) out.push(Number(c));
  }
  return out;
}

function pids(root) {
  const all = [root];
  for (let i = 0; i < all.length; i++) all.push(...children(all[i]));
  return all;
}

// cpuMs is the user and system CPU time of the tree so far.
function cpuMs(root) {
  let ticks = 0;
  for (const pid of pids(root)) {
    const stat = read(`/proc/${pid}/stat`);
    const f = stat.slice(stat.lastIndexOf(')') + 2).split(' ');
    if (f.length > 12) ticks += Number(f[11]) + Number(f[12]);
  }
  return (ticks * 1000) / CLK_TCK;
}

function fieldKb(text, name) {
  const m = text.match(new RegExp(`^${name}:\\s+(\\d+) kB`, 'm'));
  return m ? Number(m[1]) : 0;
}

// rssMb is the sum of the tree's resident sets; pssMb shares each shared
// page out among the processes that map it, so it does not double-count.
function rssMb(root) {
  return pids(root).reduce((s, p) => s + fieldKb(read(`/proc/${p}/status`), 'VmRSS'), 0) / 1024;
}

function pssMb(root) {
  return pids(root).reduce((s, p) => s + fieldKb(read(`/proc/${p}/smaps_rollup`), 'Pss'), 0) / 1024;
}

module.exports = { pids, cpuMs, rssMb, pssMb };
