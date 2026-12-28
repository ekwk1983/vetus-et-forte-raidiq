/**
 * RaidIQ guild store, on a private Google Sheet.
 *
 * Raiders' RaidIQ companions send their simulated results here; officers'
 * companions read everyone's results back. The sheet itself is never shared:
 * companions only talk to this script, and the script checks a code.
 *
 * Set-up (once, by the sheet's owner): see docs/loot-council.md.
 *   1. Run setup() from the editor. It creates the tabs and two codes.
 *   2. Deploy > New deployment > Web app, "Execute as: Me",
 *      "Who has access: Anyone". Copy the web app URL.
 *
 * Nothing here hands out loot. It stores and returns numbers.
 */

var MEMBERS = 'Members';
var ITEMS = 'Items';
var CONFIG = 'Config';
var MEMBER_HEAD = ['key', 'name', 'realm', 'class', 'spec', 'computedAt', 'uploadedAt', 'status', 'preset', 'engines (JSON)', 'items'];
var ITEM_HEAD = ['key', 'itemId', 'name', 'slot', 'WoWSims %', 'MythicSim %', 'verdict', 'direction', 'owned', 'set change', 'item (JSON)'];
var MAX_ITEMS = 3000;   // per raider
var MAX_MEMBERS = 300;
var MAX_TEXT = 200;

/** Run once from the editor. Safe to run again: existing codes are kept. */
function setup() {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  tab_(ss, MEMBERS, MEMBER_HEAD);
  tab_(ss, ITEMS, ITEM_HEAD);
  var props = PropertiesService.getScriptProperties();
  if (!props.getProperty('RAIDER_CODE')) props.setProperty('RAIDER_CODE', code_());
  if (!props.getProperty('OFFICER_CODE')) props.setProperty('OFFICER_CODE', code_());
  var cfg = ss.getSheetByName(CONFIG) || ss.insertSheet(CONFIG);
  var url = String(cfg.getRange(3, 2).getValue() || '').trim();
  var newest = String(cfg.getRange(10, 2).getValue() || '').trim();
  if (!/\/exec$/.test(url)) url = 'Paste the Web app URL here after deploying (it ends in /exec), then run invites()';
  cfg.clear();
  cfg.getRange(1, 1, 5, 2).setValues([
    ['Raider code (give to every raider: lets a companion upload)', props.getProperty('RAIDER_CODE')],
    ['Officer code (give to officers only: upload and read everyone)', props.getProperty('OFFICER_CODE')],
    ['Web app URL', url],
    ['To change the codes', 'Run newCodes() from the script editor, then hand out the new ones'],
    ['Privacy', 'Keep this sheet unshared. Companions never see it; they only talk to the script.']
  ]);
  // Type the version of the newest installer here (for example 0.2.0). Companions on an older version tell their
  // user to get the new installer.
  cfg.getRange(10, 1, 1, 2).setValues([['Newest RaidIQ version (type it here when you post a new installer)', newest]]);
  cfg.getRange(10, 2).setNumberFormat('@');
  cfg.autoResizeColumns(1, 2);
  // With the address known, the invite lines are written again (they hold the codes).
  try { invites(); } catch (err) { }
}

/** Replaces both codes. Old codes stop working at once. */
function newCodes() {
  var props = PropertiesService.getScriptProperties();
  props.setProperty('RAIDER_CODE', code_());
  props.setProperty('OFFICER_CODE', code_());
  setup();
}

/**
 * Run after deploying the web app. Writes two invite lines into the Config tab: one for raiders, one for
 * officers. A member pastes the line into the RaidIQ companion (Join guild) and is set up.
 */
function invites() {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var cfg = ss.getSheetByName(CONFIG);
  if (!cfg) { setup(); cfg = ss.getSheetByName(CONFIG); }
  var url = String(cfg.getRange(3, 2).getValue() || '').trim();
  if (!/^https:\/\/script\.google\.com\/.*\/exec$/.test(url)) {
    try { url = ScriptApp.getService().getUrl() || ''; } catch (err) { url = ''; }
  }
  if (!/^https:\/\/script\.google\.com\/.*\/exec$/.test(url)) {
    throw new Error('Paste the Web app URL (it ends in /exec) into cell B3 of the Config tab, then run invites() again.');
  }
  var props = PropertiesService.getScriptProperties();
  var make = function (code, officer) {
    var o = { u: url, c: code };
    if (officer) o.o = true;
    return 'RIQ1-' + Utilities.base64EncodeWebSafe(JSON.stringify(o)).replace(/=+$/, '');
  };
  cfg.getRange(3, 2).setValue(url);
  cfg.getRange(7, 1, 2, 2).setValues([
    ['Raider invite (send this one line to every raider)', make(props.getProperty('RAIDER_CODE'), false)],
    ['Officer invite (officers only)', make(props.getProperty('OFFICER_CODE'), true)]
  ]);
}

function doGet() {
  return json_({ ok: false, error: 'RaidIQ guild store. Use the RaidIQ companion.' });
}

function doPost(e) {
  try {
    var req = JSON.parse(e.postData.contents);
    var props = PropertiesService.getScriptProperties();
    var raider = props.getProperty('RAIDER_CODE'), officer = props.getProperty('OFFICER_CODE');
    if (!raider || !officer) return json_({ ok: false, error: 'the sheet is not set up: run setup() in the script editor' });
    var code = String(req.code || '');
    var isOfficer = same_(code, officer);
    if (!isOfficer && !same_(code, raider)) return json_({ ok: false, error: 'wrong guild code' });
    if (req.action === 'upload') return json_(upload_(req.member));
    if (req.action === 'download') {
      if (!isOfficer) return json_({ ok: false, error: 'the officer code is needed to read the guild results' });
      return json_(download_());
    }
    if (req.action === 'ping') return json_({ ok: true, officer: isOfficer, latest: newest_() });
    return json_({ ok: false, error: 'unknown action' });
  } catch (err) {
    return json_({ ok: false, error: 'bad request: ' + err });
  }
}

function upload_(m) {
  if (!m || typeof m !== 'object') return { ok: false, error: 'no member' };
  var name = text_(m.name), realm = text_(m.realm);
  if (!name || !realm) return { ok: false, error: 'name and realm are required' };
  var items = Array.isArray(m.items) ? m.items : [];
  if (items.length > MAX_ITEMS) return { ok: false, error: 'too many items' };
  var key = (name + '-' + realm).toLowerCase();
  var now = new Date().toISOString();

  var rows = [];
  for (var i = 0; i < items.length; i++) {
    var it = items[i];
    if (!it || typeof it !== 'object' || typeof it.itemId !== 'number') continue;
    var pct = (it.pct && typeof it.pct === 'object') ? it.pct : {};
    var js = JSON.stringify(it);
    if (js.length > 4000) continue;
    rows.push([key, it.itemId, safe_(text_(it.name)), safe_(text_(it.slot)), num_(pct.wowsims), num_(pct.mythicsim),
      safe_(text_(it.verdict)), safe_(text_(it.direction)), it.owned === true, safe_(text_(it.setChange)), js]);
  }
  var member = [key, safe_(name), safe_(realm), safe_(text_(m['class'])), safe_(text_(m.spec)), safe_(text_(m.computedAt)), now,
    safe_(text_(m.status)), safe_(text_(m.preset)), JSON.stringify(Array.isArray(m.engines) ? m.engines.slice(0, 8) : []), rows.length];

  var lock = LockService.getScriptLock();
  lock.waitLock(30000);
  try {
    var ss = SpreadsheetApp.getActiveSpreadsheet();
    var ms = tab_(ss, MEMBERS, MEMBER_HEAD), is = tab_(ss, ITEMS, ITEM_HEAD);
    var members = body_(ms).filter(function (r) { return r[0] !== key; });
    if (members.length >= MAX_MEMBERS) return { ok: false, error: 'the sheet is full' };
    members.push(member);
    var all = body_(is).filter(function (r) { return r[0] !== key; }).concat(rows);
    write_(ms, MEMBER_HEAD, members);
    write_(is, ITEM_HEAD, all);
  } finally {
    lock.releaseLock();
  }
  return { ok: true, items: rows.length };
}

function download_() {
  var ss = SpreadsheetApp.getActiveSpreadsheet();
  var byKey = {}, out = [];
  body_(tab_(ss, MEMBERS, MEMBER_HEAD)).forEach(function (r) {
    var engines = [];
    try { engines = JSON.parse(r[9]); } catch (err) { }
    var m = { name: plain_(r[1]), realm: plain_(r[2]), 'class': plain_(r[3]), spec: plain_(r[4]), computedAt: plain_(r[5]),
      uploadedAt: plain_(r[6]), status: plain_(r[7]), preset: plain_(r[8]), engines: engines, items: [] };
    byKey[r[0]] = m;
    out.push(m);
  });
  body_(tab_(ss, ITEMS, ITEM_HEAD)).forEach(function (r) {
    var m = byKey[r[0]];
    if (!m) return;
    try { m.items.push(JSON.parse(r[10])); } catch (err) { }
  });
  return { ok: true, fetchedAt: new Date().toISOString(), members: out };
}

// ---- helpers ----

/** The newest RaidIQ version the owner typed into the Config tab, or ''. */
function newest_() {
  try {
    var cfg = SpreadsheetApp.getActiveSpreadsheet().getSheetByName(CONFIG);
    var v = cfg ? String(cfg.getRange(10, 2).getDisplayValue() || '').trim() : '';
    return /^\d+(\.\d+){1,3}$/.test(v) ? v : '';
  } catch (err) {
    return '';
  }
}

function tab_(ss, name, head) {
  var sh = ss.getSheetByName(name) || ss.insertSheet(name);
  if (sh.getLastRow() === 0) {
    sh.getRange(1, 1, 1, head.length).setValues([head]).setFontWeight('bold');
    sh.setFrozenRows(1);
  }
  return sh;
}

function body_(sh) {
  var n = sh.getLastRow();
  if (n < 2) return [];
  return sh.getRange(2, 1, n - 1, sh.getLastColumn()).getValues();
}

function write_(sh, head, rows) {
  var n = sh.getLastRow();
  if (n > 1) sh.getRange(2, 1, n - 1, sh.getLastColumn()).clearContent();
  if (rows.length) sh.getRange(2, 1, rows.length, head.length).setValues(rows);
}

function text_(v) { return (typeof v === 'string') ? v.slice(0, MAX_TEXT) : ''; }
function num_(v) { return (typeof v === 'number' && isFinite(v)) ? v : ''; }

/** A cell that starts with = + - or @ would run as a formula. Stored with a leading apostrophe instead. */
function safe_(s) { return /^[=+\-@\t\r]/.test(s) ? "'" + s : s; }
function plain_(v) { v = String(v == null ? '' : v); return v.charAt(0) === "'" ? v.slice(1) : v; }

function same_(a, b) {
  if (a.length !== b.length) return false;
  var d = 0;
  for (var i = 0; i < a.length; i++) d |= a.charCodeAt(i) ^ b.charCodeAt(i);
  return d === 0;
}

function code_() {
  var s = '';
  for (var i = 0; i < 4; i++) s += Utilities.getUuid().replace(/-/g, '');
  return s.slice(0, 40);
}

function json_(o) {
  return ContentService.createTextOutput(JSON.stringify(o)).setMimeType(ContentService.MimeType.JSON);
}
