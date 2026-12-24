// WhiskeesFX VisualFX - weather, water, vapour and vortex effects for MSFS 2024 (formerly GroundFeel RainFX).
//
// A standalone WASM module. Everything it shows is described in \work\visualfx.ini,
// which is re-read every 2 seconds, so effects can be added, moved and re-triggered
// while the sim is running. Each [effect.*] section says which built-in MSFS visual
// effect to spawn, where on the aircraft, and under which conditions.
// Status (what it sees, what's playing, recent events) goes to \work\status.txt.
//
// v17 (24 Dec 2026, frame rate): status.txt is rewritten every second only while the app asks for it (it keeps
// changing \work\status_wanted.txt, e.g. writing the time into it; each change counts for 15 s), otherwise every
// 10 s; lights.ini is read every 2 s (was every half second).
// v15 (15 Dec 2026): an effect the sim drops straight after starting (as it does while a flight loads) waits 2 s before
// the next try instead of restarting every frame; no new effects for 5 s after the aircraft changes; at most 8 new
// effects a frame; status.txt counts starts and refusals (for the app's Debug page).
// v14 (28 Nov 2026): live light dimmers from \work\lights.ini (LightingFX brightness without a restart).
// v13 (20 Nov 2026): spray scales with runway water (L:WFX_WET_CUT), seeded at wet_start when loading into rain.
// v12 (19 Nov 2026): up to 256 effects, 48 dials per effect, a 512 KB settings file, and
// [preset.NAME] sections: shared settings an effect pulls in with `preset = NAME`
// (the effect's own lines always win, whatever order they're in).

#include <MSFS/MSFS.h>
#include <MSFS/MSFS_Core.h>
#include <MSFS/MSFS_Vars.h>
#include <MSFS/MSFS_WindowsTypes.h>
#include <SimConnect.h>
#include <MSFS/MSFS_Vfx.h>
#include <MSFS/MSFS_Events.h>

extern "C" {
typedef struct _IO_FILE FILE;
FILE* fopen(const char* path, const char* mode);
unsigned long fread(void* ptr, unsigned long size, unsigned long n, FILE* f);
unsigned long fwrite(const void* ptr, unsigned long size, unsigned long n, FILE* f);
int fclose(FILE* f);
double strtod(const char* s, char** end);
int snprintf(char* buf, unsigned long n, const char* fmt, ...);
}

// ------------------------------------------------------------------ small helpers
static double simTime = 0;
static char evts[30][200];
static int evtNext = 0, evtCount = 0;
#define LOG(...) do { char _b[180]; snprintf(_b, sizeof(_b), __VA_ARGS__); \
	snprintf(evts[evtNext], sizeof(evts[0]), "%8.1fs  %s\n", simTime, _b); \
	evtNext = (evtNext + 1) % 30; if (evtCount < 30) evtCount++; } while (0)

static bool streq(const char* a, const char* b) { while (*a && *a == *b) { a++; b++; } return *a == *b; }
static void scopy(char* d, const char* s, int n) { int i = 0; for (; s[i] && i < n - 1; i++) d[i] = s[i]; d[i] = 0; }
static char lower(char c) { return c >= 'A' && c <= 'Z' ? c + 32 : c; }
static bool containsNoCase(const char* hay, const char* needle) {
	if (!*needle) return false;
	for (; *hay; hay++) {
		int i = 0;
		while (needle[i] && lower(hay[i]) == lower(needle[i])) i++;
		if (!needle[i]) return true;
	}
	return false;
}
static char snowState[448] = "off";   // snow-on-the-wings object, for status.txt
static void lastIniReset();
static char title[256] = "";
static bool isSpace(char c) { return c == ' ' || c == '\t' || c == '\r'; }
static double clampd(double v, double lo, double hi) { return v < lo ? lo : v > hi ? hi : v; }

// ------------------------------------------------------------------ sim state
struct Sim {
	double surfCond = 0, precipRate = 0, agl = 0, gs = 0, ias = 0;
	int surfType = 0, precip = 0, nEng = 0;
	bool onGround = false, raining = false, hardSurface = false, simWet = false;
	bool inCloud = false, humid = false;
	bool cloud = false, fog = false;   // v16: in cloud / in cloud or fog, held a few seconds so cloud edges don't flicker
	double cloudHold = 0, fogHold = 0;
	double visibility = 99999;
	double n1[4] = {0}, rev[4] = {0};
	double wetness = 0;       // our own runway-water model, 0..1
	double wetScale = 1;      // spray strength from wetness (published as L:WFX_WET_CUT = 1 - this)
	bool wet = false;          // final "wet" decision
	bool touchdown = false;    // true for a short moment after the mains touch down
	double touchdownTimer = 0;
	bool wasOnGround = true;
	double airTime = 0;
};
static Sim sim;

static FsUnitId uBool, uFeet, uEnum, uKnots, uPercent, uNumber, uMmh, uMeters;
static FsUnitId uString;
static FsAVarId vTitle;
static double titleTimer = 0;
static double holdUntil = 5;   // no new effects before this time: the sim is still setting the aircraft up
static void readTitle() {
	char buf[256] = {0};
	FsVarParamArray arr;
	FsVarError err = fsVarsAVarBufferGet(vTitle, uString, arr, buf, sizeof(buf) - 1, FS_OBJECT_ID_USER_AIRCRAFT);
	buf[255] = 0;
	if (err != FS_VAR_ERROR_NONE) return;
	if (!streq(buf, title)) {
		scopy(title, buf, sizeof(title));
		lastIniReset();
		holdUntil = simTime + 5;
		LOG("aircraft: %s", title);
	}
}
static FsAVarId vOnGround, vAgl, vSurfCond, vSurfType, vGs, vIas, vN1, vRev, vPrecipState, vPrecipRate, vNumEng, vInCloud, vVis;

static double aget(FsAVarId id, FsUnitId unit, int index = -1) {
	double r = 0;
	FsVarParamVariant v;
	FsVarParamArray arr;
	if (index >= 0) {
		v.type = FsVarParamTypeInteger;
		v.intValue = (unsigned int)index;
		arr.size = 1;
		arr.array = &v;
	}
	fsVarsAVarGet(id, unit, arr, &r, FS_OBJECT_ID_USER_AIRCRAFT);
	return r;
}

// ------------------------------------------------------------------ settings
struct Global {
	double enabled = 1;
	double rainCountsAsWet = 1;
	double wetBuildMinutes = 3;   // how long heavy rain takes to make the runway fully wet
	double dryMinutes = 30;       // how long it takes to dry after rain stops
	double wetThreshold = 0.15;   // wetness above which effects count as "wet"
	double wetScaleMin = 0.3;     // spray strength on a just-damp runway (1 = full)
	double wetFull = 0.7;         // runway water at which spray is full strength
	double wetStart = 0.5;        // runway water assumed if it's already raining / wet when the flight loads
	double engineX = 5.75, engineY = -1.6, engineZ = 1.0;   // engine position (m from reference point), x mirrored
	double mainX = 3.8, mainZ = 0.0, noseZ = 16.9, groundY = -3.0;
	double touchdownSeconds = 1.5;
	// Outer engines on four-engine aircraft (A380, 747). Engines 1 and 4 use these, 2 and 3 use engine_x/y/z.
	double outerX = 0, outerY = -999, outerZ = -999;
	double humidForce = -1;       // -1 = work it out, 0 = never humid, 1 = always humid
	double humidVisibility = 3000; // visibility below this (m) counts as humid (haze, mist, fog)
	double fogVisibility = 1000;   // v16: visibility below this (m) counts as fog (the meteorological definition)
	double fogForce = -1;          // -1 = work it out, 0 = never fog or cloud, 1 = always
	double fogHoldSeconds = 3;     // cloud/fog stays on this long after leaving it
	// Snow lying on the wings (29 Nov): our own object (package whiskeesfx-aerofx-objects) spawned through SimConnect and
	// moved to the aircraft's exact position and attitude every frame. Nothing is added to the aircraft itself.
	double snowObject = 1;        // 1 = on, 0 = off
	double snowMaxKt = 95;        // gone at this ground speed (the snow has blown off)
	double snowShedKt = 60;       // starts thinning / blowing off at this ground speed
	double snowSinkM = 0.05;      // how far the patches sink into the wing as they thin out (m)
	double snowRegrowS = 600;     // after it has blown off: parked this long in falling snow before it's back
	double deiceObject = 1;       // GSX de-icing (L:FSDT_GSX_DEICING_STATE) turns it into fluid-soaked slush
	double deiceForce = 0;        // testing: 1 = act as if GSX were de-icing right now
	double deiceDelayS = 10;      // spraying for this long before the wing starts to change
	double deiceBlendS = 30;      // white snow -> de-iced slush over this many seconds of spraying
	double snowTempC = 1;         // only below this temperature (C)
	double snowDx = 0, snowDy = 0, snowDz = 0;   // fine-tune (m, aircraft axes: right, up, forward)
	// 3 Dec: keep up with the aircraft. The objects' position lands a frame late, so they trail the wing when it moves or
	// turns. Place them this many frames ahead, from how far the aircraft moved last frame (0 = off).
	double snowLead = 0;
	// When in the frame the objects are moved (live): 0 = end of frame (old, a frame late), 1 = after the physics update
	// (default), 2 = before the physics update, 3 = after the systems update.
	double snowSync = 1;
	// 3 Dec (2): aim ahead by this many milliseconds, from the aircraft's own speed and turn rate (smooth, unlike the
	// frame-to-frame steps used by snow_object_lead). Live; negative moves it back.
	double snowLeadMs = 0;   // 3 Dec: 0 looked best in testing
	// 3 Dec: the objects can't be kept perfectly on a moving aircraft, so they sink away (fade) once it moves faster
	// than snow_object_move_kt, over snow_object_move_fade seconds. They only come back after the aircraft has been
	// stopped for snow_object_move_return seconds with the temperature still below frost_object_temp.
	double moveKt = 3, moveFadeS = 10, moveReturnS = 300;
	// Frost on the wings (2 Dec): parked below frost_object_temp with no snow falling. There when you load in (as if the
	// aircraft stood overnight); after it has gone it builds up again over frost_object_regrow seconds parked in the cold.
	double frostObject = 1;       // 1 = on, 0 = off
	double frostTempC = 0;        // only below this temperature (C)
	double frostRegrowS = 1200;   // parked this long below frost_object_temp before it's back
	double frostForce = 0;        // testing: 1 = frost now while parked, whatever the weather
	double angleScale = 1;        // multiply rotate values by this (1 = degrees passed as-is; 0.0174533 if the sim wants radians)
	double maxDials = 16;         // the sim ignores EVERY dial of an effect sent more than this, so never send more
};
static Global G;

enum Anchor { A_REF, A_ENGINES, A_MAINS, A_NOSE, A_WHEELS, A_INNER, A_OUTER, A_SIDES };
enum CondVar { C_N1, C_REV, C_GS, C_IAS, C_AGL, C_WETNESS, C_V1, C_V2, C_V3, C_V4, C_V5, C_V6, C_V7, C_V8 };
// User-defined sim variables: var1 = AMBIENT TEMPERATURE, Celsius   (optional :index after the name)
struct UserVar { char spec[96] = {0}; FsAVarId id = 0; FsUnitId unit = 0; int index = -1; bool ok = false; bool lvar = false; char lname[96] = {0}; double value = 0; };
static UserVar uvars[8];
// lvar_search = word1, word2 ...  -> status.txt lists every L:var whose name contains one of the words.
static char lvarSearch[128] = "";

struct Cond {
	int kind;       // 0 = flag, 1 = comparison
	int flag;       // index into flag list
	CondVar var;
	bool greater;
	double value;
};

enum Flag { F_WET, F_DRY, F_RAINING, F_GROUND, F_AIR, F_TOUCHDOWN, F_ALWAYS, F_NEVER, F_HUMID, F_CLOUD, F_FOG };

struct EffectDef {
	char name[48];
	char guid[48];
	char node[64] = "";          // 3 Dec: attach to this node of the aircraft model (e.g. a Fenix wing bone); "" = the aircraft
	Anchor anchor = A_REF;
	double off[3] = {0, 0, 0};
	Cond conds[8];
	int nConds = 0;
	bool engineParams = false;   // pass engineIndex/engineNumber graph params
	bool on = true;
	double rot[3] = {0, 0, 0};   // pitch bank heading, mirrored on the right-hand side
	int pOff[48];                 // extra graph params: arena offsets of "name\0expression\0"  ({e} engine, {i} inboard sign)
	int nParams = 0;
	double restart = 0;           // restart = N: after switching off, let particles live N s, then drop the instance so the next start is fresh (bursts)
	unsigned setMask = 0;         // which keys this section set itself (presets fill only the rest)
	unsigned sig = 0;            // changes when spawn-time settings change, forcing a respawn
};
enum { S_GUID = 1, S_AT = 2, S_OFFSET = 4, S_ROTATE = 8, S_WHEN = 16, S_ON = 32, S_EP = 64 };

// v12 limits: 256 effects, 64 presets, 48 dials per effect, 512 KB settings file.
static const int MAX_DEFS = 256;
static const int MAX_PRESETS = 64;
static const int MAX_PARAMS = 48;
static const int PEXPR_MAX = 300;
static EffectDef defs[MAX_DEFS];
static int nDefs = 0;
static EffectDef presets[MAX_PRESETS];
static int nPresets = 0;
static char arena[786432];         // every param name + expression lives here once (presets are shared, not copied)
static int arenaUsed = 0;
static const char* pNameOf(const EffectDef& d, int k) { return arena + d.pOff[k]; }
static const char* pExprOf(const EffectDef& d, int k) { const char* s = arena + d.pOff[k]; while (*s) s++; return s + 1; }
static void setParam(EffectDef& d, const char* name, int off) {
	for (int k = 0; k < d.nParams; k++) if (streq(pNameOf(d, k), name)) { d.pOff[k] = off; return; }   // later line wins
	if (d.nParams < MAX_PARAMS) d.pOff[d.nParams++] = off;
	else LOG("effect %s: more than %d params, '%s' ignored", d.name, MAX_PARAMS, name);
}
static void applyPreset(EffectDef& d, const EffectDef& pr) {
	// Fills in everything the section hasn't set itself; params already set in the section stay.
	if (!(d.setMask & S_GUID)) scopy(d.guid, pr.guid, sizeof(d.guid));
	if (!(d.setMask & S_AT) && (pr.setMask & S_AT)) d.anchor = pr.anchor;
	if (!(d.setMask & S_EP)) d.engineParams = d.engineParams || pr.engineParams;
	if (!(d.setMask & S_OFFSET) && (pr.setMask & S_OFFSET)) for (int i = 0; i < 3; i++) d.off[i] = pr.off[i];
	if (!(d.setMask & S_ROTATE) && (pr.setMask & S_ROTATE)) for (int i = 0; i < 3; i++) d.rot[i] = pr.rot[i];
	if (!(d.setMask & S_WHEN) && (pr.setMask & S_WHEN)) { d.nConds = pr.nConds; for (int i = 0; i < pr.nConds; i++) d.conds[i] = pr.conds[i]; }
	if (!(d.setMask & S_ON) && (pr.setMask & S_ON)) d.on = pr.on;
	if (d.restart <= 0) d.restart = pr.restart;
	for (int k = 0; k < pr.nParams; k++) {
		const char* n = pNameOf(pr, k);
		bool have = false;
		for (int j = 0; j < d.nParams; j++) if (streq(pNameOf(d, j), n)) { have = true; break; }
		if (!have) setParam(d, n, pr.pOff[k]);
	}
	d.setMask |= pr.setMask & (S_GUID | S_AT | S_OFFSET | S_ROTATE | S_WHEN | S_ON);
}

static bool parseCond(const char* tok, Cond& c) {
	struct { const char* n; Flag f; } flags[] = {
		{"wet", F_WET}, {"dry", F_DRY}, {"raining", F_RAINING}, {"humid", F_HUMID}, {"cloud", F_CLOUD}, {"fog", F_FOG}, {"ground", F_GROUND}, {"air", F_AIR},
		{"touchdown", F_TOUCHDOWN}, {"always", F_ALWAYS}, {"never", F_NEVER},
	};
	for (auto& f : flags) if (streq(tok, f.n)) { c.kind = 0; c.flag = f.f; return true; }
	struct { const char* n; CondVar v; } vars[] = {
		{"n1", C_N1}, {"reverser", C_REV}, {"rev", C_REV}, {"gs", C_GS}, {"speed", C_GS}, {"ias", C_IAS},
		{"agl", C_AGL}, {"wetness", C_WETNESS},
		{"v1", C_V1}, {"v2", C_V2}, {"v3", C_V3}, {"v4", C_V4}, {"v5", C_V5}, {"v6", C_V6}, {"v7", C_V7}, {"v8", C_V8},
	};
	for (auto& v : vars) {
		int i = 0;
		while (v.n[i] && tok[i] == v.n[i]) i++;
		if (v.n[i] == 0 && (tok[i] == '>' || tok[i] == '<')) {
			c.kind = 1;
			c.var = v.v;
			c.greater = tok[i] == '>';
			char* end = nullptr;
			c.value = strtod(tok + i + 1, &end);
			return end != tok + i + 1;
		}
	}
	return false;
}

static void parseVec(const char* s, double* out) {
	char* end = nullptr;
	for (int i = 0; i < 3; i++) {
		while (isSpace(*s) || *s == ',') s++;
		double v = strtod(s, &end);
		if (end == s) return;
		out[i] = v;
		s = end;
	}
}

static bool profileActive = true;   // false while inside an [aircraft.*] section that doesn't match
static char profileName[64] = "";

static void setGlobal(const char* key, const char* val) {
	if (!profileActive) return;
	if (key[0] == 'v' && key[1] == 'a' && key[2] == 'r' && key[3] >= '1' && key[3] <= '8' && !key[4]) {
		scopy(uvars[key[3] - '1'].spec, val, sizeof(uvars[0].spec));
		return;
	}
	if (streq(key, "lvar_search")) { scopy(lvarSearch, val, sizeof(lvarSearch)); return; }
	struct { const char* k; double* v; } keys[] = {
		{"enabled", &G.enabled}, {"rain_counts_as_wet", &G.rainCountsAsWet},
		{"humid_force", &G.humidForce}, {"humid_visibility", &G.humidVisibility},
		{"fog_visibility", &G.fogVisibility}, {"fog_force", &G.fogForce}, {"fog_hold_seconds", &G.fogHoldSeconds},
		{"wet_build_minutes", &G.wetBuildMinutes}, {"dry_minutes", &G.dryMinutes}, {"wet_threshold", &G.wetThreshold}, {"wet_scale_min", &G.wetScaleMin}, {"wet_full", &G.wetFull}, {"wet_start", &G.wetStart},
		{"engine_x", &G.engineX}, {"engine_y", &G.engineY}, {"engine_z", &G.engineZ},
		{"main_gear_x", &G.mainX}, {"main_gear_z", &G.mainZ}, {"nose_gear_z", &G.noseZ}, {"ground_y", &G.groundY},
		{"touchdown_seconds", &G.touchdownSeconds},
		{"engine_outer_x", &G.outerX}, {"engine_outer_y", &G.outerY}, {"engine_outer_z", &G.outerZ},
		{"snow_object", &G.snowObject}, {"snow_object_max_kt", &G.snowMaxKt}, {"snow_object_temp", &G.snowTempC},
		{"snow_object_shed_kt", &G.snowShedKt}, {"snow_object_sink", &G.snowSinkM}, {"snow_object_regrow", &G.snowRegrowS},
		{"deice_object", &G.deiceObject}, {"deice_blend", &G.deiceBlendS}, {"deice_force", &G.deiceForce}, {"deice_delay", &G.deiceDelayS},
		{"frost_object", &G.frostObject}, {"frost_object_temp", &G.frostTempC}, {"frost_object_regrow", &G.frostRegrowS}, {"frost_force", &G.frostForce},
		{"snow_object_lead", &G.snowLead}, {"snow_object_sync", &G.snowSync}, {"snow_object_lead_ms", &G.snowLeadMs}, {"snow_object_move_kt", &G.moveKt}, {"snow_object_move_fade", &G.moveFadeS}, {"snow_object_move_return", &G.moveReturnS},
		{"snow_object_dx", &G.snowDx}, {"snow_object_dy", &G.snowDy}, {"snow_object_dz", &G.snowDz},
		{"angle_scale", &G.angleScale},
		{"max_dials", &G.maxDials},
	};
	for (auto& k : keys) if (streq(key, k.k)) { char* e; double v = strtod(val, &e); if (e != val) *k.v = v; }
}

static void setEffect(EffectDef& d, const char* key, const char* val) {
	if (streq(key, "guid")) { scopy(d.guid, val, sizeof(d.guid)); d.setMask |= S_GUID; }
	else if (streq(key, "node")) scopy(d.node, val, sizeof(d.node));
	else if (streq(key, "on")) { d.on = strtod(val, nullptr) > 0; d.setMask |= S_ON; }
	else if (streq(key, "offset")) { parseVec(val, d.off); d.setMask |= S_OFFSET; }
	else if (streq(key, "engine_params")) { d.engineParams = strtod(val, nullptr) > 0; d.setMask |= S_EP; }
	else if (streq(key, "rotate")) { parseVec(val, d.rot); d.setMask |= S_ROTATE; }
	else if (streq(key, "restart")) d.restart = strtod(val, nullptr);
	else if (streq(key, "preset")) {
		// preset = NAME [NAME2 ...]: fill in from [preset.NAME] sections defined ABOVE this one (first name wins)
		const char* p = val;
		while (*p) {
			while (isSpace(*p) || *p == ',') p++;
			char nm[48]; int n = 0;
			while (*p && !isSpace(*p) && *p != ',' && n < 47) nm[n++] = *p++;
			nm[n] = 0;
			if (!n) break;
			bool found = false;
			for (int i = 0; i < nPresets; i++) if (streq(presets[i].name, nm)) { applyPreset(d, presets[i]); found = true; break; }
			if (!found) LOG("%s: preset '%s' not found (presets must come before the effects that use them)", d.name, nm);
		}
	}
	else if (streq(key, "param")) {
		const char* p = val; char nm[32]; int n = 0;
		while (*p && !isSpace(*p) && n < 31) nm[n++] = *p++;
		nm[n] = 0;
		while (*p && !isSpace(*p)) p++;
		while (isSpace(*p)) p++;
		int len = 0; while (p[len]) len++;
		if (len > PEXPR_MAX) { LOG("%s: param %s longer than %d characters, cut", d.name, nm, PEXPR_MAX); len = PEXPR_MAX; }
		if (!n || !len) { LOG("effect %s: param needs a name and an expression", d.name); return; }
		if (arenaUsed + n + len + 2 > (int)sizeof(arena)) { LOG("settings too big: param %s ignored", nm); return; }
		int off = arenaUsed;
		for (int i = 0; i < n; i++) arena[arenaUsed++] = nm[i];
		arena[arenaUsed++] = 0;
		for (int i = 0; i < len; i++) arena[arenaUsed++] = p[i];
		arena[arenaUsed++] = 0;
		setParam(d, nm, off);
	}
	else if (streq(key, "at")) {
		d.setMask |= S_AT;
		if (streq(val, "engines")) { d.anchor = A_ENGINES; if (!(d.setMask & S_EP)) d.engineParams = true; }
		else if (streq(val, "mains")) d.anchor = A_MAINS;
		else if (streq(val, "nose")) d.anchor = A_NOSE;
		else if (streq(val, "wheels")) d.anchor = A_WHEELS;
		else if (streq(val, "inner_engines")) { d.anchor = A_INNER; if (!(d.setMask & S_EP)) d.engineParams = true; }
		else if (streq(val, "outer_engines")) { d.anchor = A_OUTER; if (!(d.setMask & S_EP)) d.engineParams = true; }
		else if (streq(val, "sides")) d.anchor = A_SIDES;   // left + right copy, offset x = distance out from the centreline
		else d.anchor = A_REF;
	} else if (streq(key, "when")) {
		d.setMask |= S_WHEN;
		d.nConds = 0;
		char tok[32];
		const char* p = val;
		while (*p && d.nConds < 8) {
			while (isSpace(*p) || *p == ',') p++;
			int n = 0;
			while (*p && !isSpace(*p) && *p != ',' && n < 31) tok[n++] = *p++;
			tok[n] = 0;
			if (n == 0) break;
			Cond c;
			if (parseCond(tok, c)) d.conds[d.nConds++] = c;
			else LOG("effect %s: didn't understand condition '%s'", d.name, tok);
		}
	}
}

static void parseIni(const char* text) {
	Global fresh;
	G = fresh;
	nDefs = 0;
	nPresets = 0;
	arenaUsed = 0;
	for (auto& u : uvars) u.spec[0] = 0;
	lvarSearch[0] = 0;
	profileActive = true;
	profileName[0] = 0;
	EffectDef* cur = nullptr;
	const char* p = text;
	static char line[1024];
	while (*p) {
		int n = 0;
		while (*p && *p != '\n') { if (n < 1023) line[n++] = *p; p++; }
		if (*p == '\n') p++;
		line[n] = 0;
		char* s = line;
		while (isSpace(*s)) s++;
		char* e = s + 0; while (*e) e++;
		while (e > s && isSpace(e[-1])) *--e = 0;
		if (!*s || *s == '#' || *s == ';') continue;
		if (*s == '[') {
			char* close = s; while (*close && *close != ']') close++;
			*close = 0;
			const char* name = s + 1;
			if (name[0] == 'e' && name[1] == 'f' && name[2] == 'f' && name[3] == 'e' && name[4] == 'c' && name[5] == 't' && name[6] == '.') {
				if (nDefs < MAX_DEFS) {
					EffectDef blank;
					defs[nDefs] = blank;
					cur = &defs[nDefs++];
					scopy(cur->name, name + 7, sizeof(cur->name));
				} else { cur = nullptr; LOG("more than %d effects: [effect.%s] ignored", MAX_DEFS, name + 7); }
				profileActive = true;
			} else if (name[0] == 'p' && name[1] == 'r' && name[2] == 'e' && name[3] == 's' && name[4] == 'e' && name[5] == 't' && name[6] == '.') {
				// [preset.NAME]: shared settings (guid, at, when, params...) that effects pull in with preset = NAME
				if (nPresets < MAX_PRESETS) {
					EffectDef blank;
					presets[nPresets] = blank;
					cur = &presets[nPresets++];
					scopy(cur->name, name + 7, sizeof(cur->name));
				} else { cur = nullptr; LOG("more than %d presets", MAX_PRESETS); }
				profileActive = true;
			} else if (name[0] == 'a' && containsNoCase(name, "aircraft.")) {
				// [aircraft.fenix a321] - the following settings apply only if the loaded aircraft's title contains that text.
				cur = nullptr;
				profileActive = containsNoCase(title, name + 9);
				if (profileActive && !profileName[0]) scopy(profileName, name + 9, sizeof(profileName));
			} else { cur = nullptr; profileActive = true; }
			continue;
		}
		char* eq = s; while (*eq && *eq != '=') eq++;
		if (!*eq) continue;
		char* ke = eq; while (ke > s && isSpace(ke[-1])) ke--;
		*ke = 0;
		char* v = eq + 1; while (isSpace(*v)) v++;
		char* hash = v; while (*hash && *hash != '#') hash++;
		while (hash > v && isSpace(hash[-1])) hash--;
		*hash = 0;
		if (cur) setEffect(*cur, s, v); else setGlobal(s, v);
	}
	// Spawn-time signature (guid, params, engine params) so edits respawn the effect.
	for (int i = 0; i < nDefs; i++) {
		EffectDef& d = defs[i];
		unsigned h = 2166136261u;
		auto mix = [&](const char* t) { for (; *t; t++) h = (h ^ (unsigned char)*t) * 16777619u; h = (h ^ 0xff) * 16777619u; };
		mix(d.guid); mix(d.node);
		for (int k = 0; k < d.nParams; k++) { mix(pNameOf(d, k)); mix(pExprOf(d, k)); }
		h ^= d.engineParams ? 0x5bd1e995u : 0;
		d.sig = h;
	}
	// Resolve user variables.
	for (int i = 0; i < 8; i++) {
		UserVar& u = uvars[i];
		u.ok = false; u.index = -1; u.value = 0;
		if (!u.spec[0]) continue;
		char name[96]; scopy(name, u.spec, sizeof(name));
		char* comma = name; while (*comma && *comma != ',') comma++;
		const char* unit = "Number";
		if (*comma) { *comma = 0; unit = comma + 1; while (isSpace(*unit)) unit++; }
		char* e = comma; while (e > name && isSpace(e[-1])) *--e = 0;
		u.lvar = (name[0] == 'L' || name[0] == 'l') && name[1] == ':';
		if (u.lvar) {
			const char* ln = name + 2; while (isSpace(*ln)) ln++;
			scopy(u.lname, ln, sizeof(u.lname));
			u.unit = fsVarsGetUnitId(unit);
			u.id = fsVarsGetLVarId(u.lname);
			u.ok = u.id != FS_VAR_INVALID_ID;
			if (!u.ok) LOG("var%d: L:%s not found yet (will keep trying)", i + 1, u.lname);
			continue;
		}
		char* colon = name; while (*colon && *colon != ':') colon++;
		if (*colon) { *colon = 0; u.index = (int)strtod(colon + 1, nullptr); }
		u.id = fsVarsGetAVarId(name);
		u.unit = fsVarsGetUnitId(unit);
		u.ok = u.id != (FsAVarId)-1;
		if (!u.ok) LOG("var%d: sim doesn't know '%s'", i + 1, name);
	}
	if (G.outerY < -900) G.outerY = G.engineY;
	if (G.outerZ < -900) G.outerZ = G.engineZ;
}

static char lastIni[524288];
static void lastIniReset() { lastIni[0] = 0; }
static void loadIni() {
	FILE* f = fopen("\\work\\visualfx.ini", "rb");
	if (!f) return;
	static char buf[524288];
	unsigned long n = fread(buf, 1, sizeof(buf) - 1, f);
	fclose(f);
	buf[n] = 0;
	if (streq(buf, lastIni)) return;
	scopy(lastIni, buf, sizeof(lastIni));
	parseIni(buf);
	LOG("settings loaded: %d effects, %d presets, %d KB of dials%s%s", nDefs, nPresets, arenaUsed / 1024, profileName[0] ? ", aircraft profile: " : "", profileName);
}

// ------------------------------------------------------------------ effect instances
// Each definition can have up to 3 instances (left/right engine, left/right/nose wheel).
struct Inst {
	FsVfxId id = FSVFXID_NULL;
	bool playing = false;
	FsVec3d off = {0, 0, 0};
	char guid[48] = {0};
	unsigned sig = 0;
	FsVec3d rot = {0, 0, 0};
	double retry = 0;
	double born = 0;      // when it was last started
	double kill = 0;      // restart countdown after switching off
	int failures = 0;
	bool warnedDials = false;
};
static Inst inst[MAX_DEFS][4];
static unsigned long starts = 0, refused = 0;   // since the module loaded
static int startBudget = 0;                      // new effects still allowed this frame
static const int STARTS_PER_FRAME = 8;
static const double MIN_LIFE = 2.0;              // gone sooner than this = the sim didn't want it
static char instName[MAX_DEFS][48];   // which definition each row was last used for

static void stopInst(Inst& in, bool destroy) {
	if (in.id != FSVFXID_NULL) {
		if (in.playing) fsVfxStopInstance(in.id);
		if (destroy) { fsVfxDestroyInstance(in.id); in.id = FSVFXID_NULL; }
	}
	in.playing = false;
}

static double condValue(CondVar v, int engine) {
	switch (v) {
	case C_N1: case C_REV: {
		const double* a = v == C_N1 ? sim.n1 : sim.rev;
		if (engine >= 0) return a[engine];
		double m = 0; for (int e = 0; e < 4; e++) if (a[e] > m) m = a[e];
		return m;
	}
	case C_GS: return sim.gs;
	case C_IAS: return sim.ias;
	case C_AGL: return sim.agl;
	case C_WETNESS: return sim.wetness * 100;
	default: return uvars[v - C_V1].value;
	}
	return 0;
}

static bool evalConds(const EffectDef& d, int engine) {
	for (int i = 0; i < d.nConds; i++) {
		const Cond& c = d.conds[i];
		bool ok = true;
		if (c.kind == 0) {
			switch (c.flag) {
			case F_WET: ok = sim.wet; break;
			case F_DRY: ok = !sim.wet; break;
			case F_RAINING: ok = sim.raining; break;
			case F_HUMID: ok = sim.humid; break;
			case F_CLOUD: ok = sim.cloud; break;
			case F_FOG: ok = sim.fog; break;
			case F_GROUND: ok = sim.onGround; break;
			case F_AIR: ok = !sim.onGround; break;
			case F_TOUCHDOWN: ok = sim.touchdown; break;
			case F_ALWAYS: ok = true; break;
			case F_NEVER: ok = false; break;
			}
		} else {
			double v = condValue(c.var, engine);
			ok = c.greater ? v > c.value : v < c.value;
		}
		if (!ok) return false;
	}
	return true;
}

static void driveInst(int di, int k, Inst& in, const EffectDef& d, bool want, FsVec3d off, int engine, double dt, bool mirror) {
	if (in.id != FSVFXID_NULL && !fsVfxIsValid(in.id)) {
		in.id = FSVFXID_NULL; in.playing = false;
		if (simTime - in.born < MIN_LIFE) { in.retry = 2.0; refused++; }   // never restart it every frame
	}
	if (in.id != FSVFXID_NULL && in.sig != d.sig) stopInst(in, true); // effect/params changed in settings
	double sc = G.angleScale;
	FsVec3d pbh = {d.rot[0] * sc, d.rot[1] * sc * (mirror ? -1 : 1), d.rot[2] * sc * (mirror ? -1 : 1)};
	if (!want) {
		if (in.id == FSVFXID_NULL) in.retry = 0;   // not wanted: nothing to retry (and no stale FAILED in the status)
		if (in.playing) {
			fsVfxStopInstance(in.id); in.playing = false; LOG("%s[%d] off", d.name, k);
			if (d.restart > 0) in.kill = d.restart;
		} else if (in.kill > 0 && in.id != FSVFXID_NULL) {
			in.kill -= dt;
			if (in.kill <= 0) stopInst(in, true);
		}
		return;
	}
	if (in.kill > 0 && !in.playing && in.id != FSVFXID_NULL) { stopInst(in, true); in.kill = 0; }   // start fresh
	if (in.id == FSVFXID_NULL) {
		if (in.retry > 0) { in.retry -= dt; return; }
		if (simTime < holdUntil || startBudget <= 0) return;
		startBudget--; starts++;
		FsVfxGraphParam params[MAX_PARAMS + 2];
		static char exprs[MAX_PARAMS][PEXPR_MAX + 64];
		char idx[4] = {(char)('1' + (engine < 0 ? 0 : engine)), 0};
		int np = 0;
		if (d.engineParams) {
			params[0].paramName = "engineIndex";
			params[0].RPNExpression = idx;
			params[1].paramName = "engineNumber";
			params[1].RPNExpression = "(A:NUMBER OF ENGINES, Number)";
			np = 2;
		}
		for (int q = 0; q < d.nParams; q++) {
			// substitute {e} with this instance's engine number (1-based)
			const char* src = pExprOf(d, q); char* dst = exprs[q]; int n = 0;
			while (*src && n < PEXPR_MAX + 56) {
				if (src[0] == '{' && src[1] == 'e' && src[2] == '}') { dst[n++] = idx[0]; src += 3; }
				else if (src[0] == '{' && src[1] == 'i' && src[2] == '}') { if (off.x > 0) dst[n++] = '-'; dst[n++] = '1'; src += 3; } // inboard sign: +x is the aircraft's left
				else dst[n++] = *src++;
			}
			dst[n] = 0;
			params[np].paramName = pNameOf(d, q);
			params[np].RPNExpression = exprs[q];
			np++;
		}
		// Over the limit the sim drops all of them (1 m default puffs), so send the first maxDials only:
		// the effect's own dials come first, then its preset's, so what's cut is the least specific.
		int cap = (int)G.maxDials;
		if (cap > 0 && np > cap) {
			if (!in.warnedDials) { LOG("%s: %d dials, the sim takes %d - the last %d are not sent", d.name, np, cap, np - cap); in.warnedDials = true; }
			np = cap;
		}
		in.id = fsVfxSpawnOnSimObject(d.guid, SIM_OBJECT_ID_USER, d.node[0] ? d.node : nullptr, off, pbh, -1.f, np ? params : nullptr, np);
		if (in.id == FSVFXID_NULL) {
			in.failures++;
			in.retry = in.failures < 5 ? 2.0 : 30.0;
			LOG("%s[%d] spawn FAILED (guid %s) - retrying", d.name, k, d.guid);
			return;
		}
		in.failures = 0;
		in.born = simTime;
		scopy(in.guid, d.guid, sizeof(in.guid));
		in.sig = d.sig;
		in.rot = pbh;
		in.off = off;
		in.playing = true;
		LOG("%s[%d] on at (%.2f, %.2f, %.2f)", d.name, k, off.x, off.y, off.z);
		return;
	}
	double dx = in.off.x - off.x, dy = in.off.y - off.y, dz = in.off.z - off.z;
	if (dx * dx + dy * dy + dz * dz > 1e-6) { fsVfxSetOffset(in.id, off); in.off = off; }
	double rx = in.rot.x - pbh.x, ry = in.rot.y - pbh.y, rz = in.rot.z - pbh.z;
	if (rx * rx + ry * ry + rz * rz > 1e-9) { fsVfxSetRotation(in.id, pbh); in.rot = pbh; LOG("%s[%d] rotated", d.name, k); }
	if (!in.playing) { fsVfxPlayInstance(in.id); in.playing = true; LOG("%s[%d] on", d.name, k); }
}

static void stopAll(bool destroy) {
	for (int i = 0; i < MAX_DEFS; i++) for (int k = 0; k < 4; k++) stopInst(inst[i][k], destroy);
}

// ------------------------------------------------------------------ sim reading + wetness model
static void readSim(double dt) {
	sim.surfCond = aget(vSurfCond, uEnum);
	sim.surfType = (int)aget(vSurfType, uEnum);
	sim.precip = (int)aget(vPrecipState, uNumber);
	sim.precipRate = aget(vPrecipRate, uMmh);
	sim.raining = (sim.precip & 4) != 0;
	sim.inCloud = aget(vInCloud, uBool) > 0.5;
	sim.visibility = aget(vVis, uMeters);
	// MSFS has no humidity or dew point variable, so: rain, cloud or poor visibility count as humid.
	sim.humid = G.humidForce >= 0 ? G.humidForce > 0
	          : (sim.raining || (sim.precip & 8) || sim.inCloud || (sim.visibility > 0 && sim.visibility < G.humidVisibility));   // v10: falling snow counts too
	// v16: what a light needs to show its beam or light up the air: cloud or fog, not rain alone
	bool fogNow = sim.inCloud || (sim.visibility > 0 && sim.visibility < G.fogVisibility);
	sim.cloudHold = sim.inCloud ? G.fogHoldSeconds : (sim.cloudHold > dt ? sim.cloudHold - dt : 0);
	sim.fogHold = fogNow ? G.fogHoldSeconds : (sim.fogHold > dt ? sim.fogHold - dt : 0);
	sim.cloud = G.fogForce >= 0 ? G.fogForce > 0 : (sim.inCloud || sim.cloudHold > 0);
	sim.fog = G.fogForce >= 0 ? G.fogForce > 0 : (fogNow || sim.fogHold > 0);
	int t = sim.surfType;
	sim.hardSurface = t == 0 || t == 4 || t == 15 || t == 17 || t == 19 || t == 23;
	sim.simWet = sim.surfCond == 1;
	sim.agl = aget(vAgl, uFeet);
	sim.onGround = aget(vOnGround, uBool) > 0;
	sim.gs = aget(vGs, uKnots);
	sim.ias = aget(vIas, uKnots);
	sim.nEng = (int)aget(vNumEng, uNumber);
	static double lvarRetry = 0;
	lvarRetry -= dt;
	for (int i = 0; i < 8; i++) {
		UserVar& u = uvars[i];
		if (!u.spec[0]) continue;
		if (u.lvar) {
			if (!u.ok && lvarRetry <= 0) {
				u.id = fsVarsGetLVarId(u.lname);
				u.ok = u.id != FS_VAR_INVALID_ID;
				if (u.ok) LOG("var%d: found L:%s", i + 1, u.lname);
			}
			double r = 0;
			if (u.ok && fsVarsLVarGet(u.id, u.unit, &r) == FS_VAR_ERROR_NONE) u.value = r;
		} else if (u.ok) u.value = aget(u.id, u.unit, u.index);
	}
	if (lvarRetry <= 0) lvarRetry = 2.0;
	for (int e = 0; e < 4; e++) {
		sim.n1[e] = e < sim.nEng ? aget(vN1, uPercent, e + 1) : 0;
		sim.rev[e] = e < sim.nEng ? aget(vRev, uPercent, e + 1) : 0;
	}

	// Runway water model: builds while it rains (faster in heavier rain), dries slowly afterwards.
	double rate = sim.raining ? clampd(sim.precipRate > 0 ? sim.precipRate / 8.0 : 0.5, 0.2, 2.0) : 0;
	if (sim.simWet) rate = rate < 0.5 ? 0.5 : rate;
	if (rate > 0) sim.wetness += dt / (60.0 * (G.wetBuildMinutes > 0.05 ? G.wetBuildMinutes : 0.05)) * rate;
	else sim.wetness -= dt / (60.0 * (G.dryMinutes > 0.05 ? G.dryMinutes : 0.05));
	static bool wetSeeded = false;   // loading into rain: assume it has been raining for a while
	if (!wetSeeded && simTime > 3) { wetSeeded = true; if (sim.raining || sim.simWet) sim.wetness = sim.wetness > G.wetStart ? sim.wetness : G.wetStart; }
	sim.wetness = clampd(sim.wetness, 0, 1);
	// Spray strength from how wet the runway is, published for the effects as L:WFX_WET_CUT (how much to take
	// off: 0 = full spray). Effects multiply by "1 (L:WFX_WET_CUT, Number) -", so an older module (L:var = 0)
	// leaves them at full strength.
	{
		double span = G.wetFull - G.wetThreshold; if (span < 0.01) span = 0.01;
		double t = clampd((sim.wetness - G.wetThreshold) / span, 0, 1);
		t = t * t * (3 - 2 * t);
		if (sim.simWet && t < 0.25) t = 0.25;
		sim.wetScale = G.wetScaleMin + (1 - G.wetScaleMin) * t;
		static int cutId = -1;
		if (cutId < 0) cutId = (int)fsVarsRegisterLVar("WFX_WET_CUT");
		if (cutId >= 0) fsVarsLVarSet(cutId, uNumber, 1 - sim.wetScale);
	}
	sim.wet = sim.hardSurface && (sim.simWet || sim.wetness > G.wetThreshold || (G.rainCountsAsWet > 0 && sim.raining));

	// Touchdown detection.
	if (!sim.onGround) sim.airTime += dt;
	if (sim.onGround && !sim.wasOnGround && sim.airTime > 2) {
		sim.touchdownTimer = G.touchdownSeconds;
		LOG("touchdown at %.0f kt (wet=%d)", sim.gs, sim.wet);
	}
	if (sim.onGround) sim.airTime = 0;
	sim.wasOnGround = sim.onGround;
	if (sim.touchdownTimer > 0) sim.touchdownTimer -= dt;
	sim.touchdown = sim.touchdownTimer > 0;
}

// ------------------------------------------------------------------ live light dimmers (LightingFX, v14)
// \work\lights.ini is written by the app's Lighting page (read every 2 s, applied when it changes):
//   aircraft = fenix        act only when the aircraft title contains this text (empty = any aircraft)
//   dimmer.25 = 0.50        scale for LIGHT POTENTIOMETER:25 while the aircraft has that light on (0..1)
//   show = 1                list every potentiometer above 0 in status.txt (flick a switch to see its number)
//   method = 0              how to write: 0 = LIGHT_POTENTIOMETER_<n>_SET (1..30), 1 = LIGHT_POTENTIOMETER_SET,
//                           2 = set the A:var directly. Lets us try another way without rebuilding.
// Aircraft like the Fenix tie each light to a potentiometer and set it to 100 % when the switch is on; the light's
// brightness is its .fx intensity times that. We multiply the aircraft's value by the scale and write it back.
// When the aircraft writes a new value (switch cycled) we scale that one. If it keeps overwriting us (8 times in
// 2 s) we leave that dimmer alone for 30 s and say so, rather than make the light flicker.
// Removing a dimmer (or switching to another aircraft) puts the aircraft's own value back.
struct Dimmer {
	int index = 0;
	double scale = 1;
	double acValue = 0;      // what the aircraft last set (percent)
	double written = -1;     // what we last wrote (percent), -1 = nothing
	double wroteScale = -1;  // scale used for that write
	int overwrites = 0; double window = 0; double backoff = 0;
	bool wanted = false;     // still in lights.ini
};
static const int MAX_DIM = 40;
static Dimmer dims[MAX_DIM];
static int nDims = 0;
static char dimAircraft[64] = "";
static bool dimShow = false, dimActive = false;
static int dimMethod = 0;
static FsAVarId vPot;
static char lastLights[4096] = "x";

static void potWrite(int index, double percent) {
	if (percent < 0) percent = 0;
	if (percent > 100) percent = 100;
	unsigned int v = (unsigned int)(percent + 0.5);
	if (dimMethod == 2) {
		FsVarParamVariant p; p.type = FsVarParamTypeInteger; p.intValue = (unsigned int)index;
		FsVarParamArray arr; arr.size = 1; arr.array = &p;
		fsVarsAVarSet(vPot, uPercent, arr, (double)v, FS_OBJECT_ID_USER_AIRCRAFT);
		return;
	}
	if (dimMethod == 0 && index >= 1 && index <= 30) {
		FsEventId ev = index <= 10 ? KEY_LIGHT_POTENTIOMETER_1_SET + (index - 1) : KEY_LIGHT_POTENTIOMETER_11_SET + (index - 11);
		FsVarParamVariant p; p.type = FsVarParamTypeInteger; p.intValue = v;
		FsVarParamArray arr; arr.size = 1; arr.array = &p;
		fsEventsTriggerKeyEvent(ev, arr);
		return;
	}
	FsVarParamVariant p[2];
	p[0].type = FsVarParamTypeInteger; p[0].intValue = (unsigned int)index;
	p[1].type = FsVarParamTypeInteger; p[1].intValue = v;
	FsVarParamArray arr; arr.size = 2; arr.array = p;
	fsEventsTriggerKeyEvent(KEY_LIGHT_POTENTIOMETER_SET, arr);
}
static double potRead(int index) { return aget(vPot, uPercent, index); }

static void restoreDimmer(Dimmer& d) {
	// Put the aircraft's own value back if the light is still showing our scaled value.
	if (d.written >= 0 && d.acValue > 0.5 && __builtin_fabs(potRead(d.index) - d.written) < 1.5) potWrite(d.index, d.acValue);
	d.written = -1; d.wroteScale = -1;
}

static void loadLights() {
	FILE* f = fopen("\\work\\lights.ini", "rb");
	static char buf[4096];
	unsigned long n = 0;
	if (f) { n = fread(buf, 1, sizeof(buf) - 1, f); fclose(f); }
	buf[n] = 0;
	if (streq(buf, lastLights)) return;
	scopy(lastLights, buf, sizeof(lastLights));
	for (int i = 0; i < nDims; i++) dims[i].wanted = false;
	dimAircraft[0] = 0; dimShow = false; dimMethod = 0;
	const char* p = buf;
	char line[256];
	while (*p) {
		int k = 0;
		while (*p && *p != '\n') { if (k < 255) line[k++] = *p; p++; }
		if (*p == '\n') p++;
		line[k] = 0;
		char* s = line; while (isSpace(*s)) s++;
		char* h = s; while (*h && *h != '#') h++;
		*h = 0;
		char* eq = s; while (*eq && *eq != '=') eq++;
		if (!*eq) continue;
		char* ke = eq; while (ke > s && isSpace(ke[-1])) ke--;
		*ke = 0;
		char* v = eq + 1; while (isSpace(*v)) v++;
		char* ve = v; while (*ve) ve++;
		while (ve > v && isSpace(ve[-1])) *--ve = 0;
		if (streq(s, "aircraft")) scopy(dimAircraft, v, sizeof(dimAircraft));
		else if (streq(s, "show")) dimShow = strtod(v, nullptr) > 0;
		else if (streq(s, "method")) dimMethod = (int)strtod(v, nullptr);
		else if (s[0] == 'd' && s[1] == 'i' && s[2] == 'm' && s[3] == 'm' && s[4] == 'e' && s[5] == 'r' && s[6] == '.') {
			int idx = (int)strtod(s + 7, nullptr);
			if (idx < 1 || idx > 99) continue;
			double sc = clampd(strtod(v, nullptr), 0, 1);
			Dimmer* d = nullptr;
			for (int i = 0; i < nDims; i++) if (dims[i].index == idx) d = &dims[i];
			if (!d && nDims < MAX_DIM) { Dimmer blank; dims[nDims] = blank; d = &dims[nDims++]; d->index = idx; }
			if (d) { d->scale = sc; d->wanted = true; }
		}
	}
	// Dimmers that were taken out: give the aircraft its value back, then forget them.
	int w = 0;
	for (int i = 0; i < nDims; i++) {
		if (!dims[i].wanted) { restoreDimmer(dims[i]); LOG("dimmer %d removed", dims[i].index); continue; }
		dims[w++] = dims[i];
	}
	nDims = w;
	LOG("lights.ini: %d dimmers%s%s, method %d", nDims, dimAircraft[0] ? " for " : "", dimAircraft, dimMethod);
}

static bool dimTitleMatch() {
	// aircraft = fenix, fnx  -> any of the comma-separated words in the title (e.g. "FenixA319 IAE WF SD")
	if (!dimAircraft[0]) return true;
	const char* p = dimAircraft;
	while (*p) {
		while (*p == ',' || isSpace(*p)) p++;
		char w[64]; int n = 0;
		while (*p && *p != ',' && n < 63) w[n++] = *p++;
		while (n > 0 && isSpace(w[n - 1])) n--;
		w[n] = 0;
		if (n && containsNoCase(title, w)) return true;
	}
	return false;
}

static void driveDimmers(double dt) {
	bool match = dimTitleMatch();
	if (match != dimActive) {
		if (!match) for (int i = 0; i < nDims; i++) restoreDimmer(dims[i]);
		dimActive = match;
	}
	if (!match) return;
	for (int i = 0; i < nDims; i++) {
		Dimmer& d = dims[i];
		d.window -= dt;
		if (d.window <= 0) { d.window = 2.0; d.overwrites = 0; }
		if (d.backoff > 0) { d.backoff -= dt; continue; }
		double cur = potRead(d.index);
		if (cur < 0.5) { d.acValue = 0; d.written = -1; continue; }            // light off: nothing to do
		bool ours = d.written >= 0 && __builtin_fabs(cur - d.written) < 1.0;
		if (ours && d.wroteScale == d.scale) continue;                         // already at our value
		if (!ours) {                                                           // the aircraft set a new value
			d.acValue = cur;
			if (d.written >= 0 && ++d.overwrites >= 8) {
				d.backoff = 30; d.written = -1;
				LOG("dimmer %d: the aircraft keeps resetting it - leaving it alone for 30 s", d.index);
				continue;
			}
		}
		if (d.scale >= 0.999) {                                                // full: give the aircraft's value back
			if (ours) potWrite(d.index, d.acValue);
			d.written = -1; d.wroteScale = -1;
			continue;
		}
		double want = d.acValue * d.scale;
		if (want < 1) want = 1;                                                // 0 would read as "off" next frame
		potWrite(d.index, want);
		d.written = (double)(unsigned int)(want + 0.5);
		d.wroteScale = d.scale;
	}
}

static int statusDimmers(char* buf, int n, int cap) {
	if (!nDims && !dimShow) return n;
	n += snprintf(buf + n, cap - n, "\nlight dimmers (lights.ini%s%s, %s):\n", dimAircraft[0] ? ", aircraft " : "", dimAircraft,
		dimActive ? "active" : "not this aircraft");
	for (int i = 0; i < nDims && n < cap - 200; i++) {
		const Dimmer& d = dims[i];
		n += snprintf(buf + n, cap - n, "  dimmer.%-3d scale %.2f  now %.0f%%  aircraft %.0f%%  %s\n", d.index, d.scale, potRead(d.index), d.acValue,
			d.backoff > 0 ? "BACKED OFF (aircraft keeps resetting it)" : d.written >= 0 ? "dimmed" : d.acValue > 0.5 ? "full" : "light off");
	}
	if (dimShow) {
		n += snprintf(buf + n, cap - n, "potentiometers above 0:");
		int shown = 0;
		for (int k = 1; k <= 99 && n < cap - 40; k++) {
			double v = potRead(k);
			if (v > 0.5) { n += snprintf(buf + n, cap - n, "  %d=%.0f%%", k, v); shown++; }
		}
		n += snprintf(buf + n, cap - n, shown ? "\n" : "  (none)\n");
	}
	return n;
}

// ------------------------------------------------------------------ status file
static unsigned long frames = 0;
static const char* anchorName(Anchor a) {
	switch (a) { case A_ENGINES: return "engines"; case A_MAINS: return "mains"; case A_NOSE: return "nose"; case A_WHEELS: return "wheels"; case A_INNER: return "inner"; case A_OUTER: return "outer"; case A_SIDES: return "sides"; default: return "ref"; }
}
static void writeStatus() {
	static char buf[98304];
	int n = snprintf(buf, sizeof(buf),
		"WhiskeesFX VisualFX status (every second while the app asks for it, otherwise every 10 s)\n"
		"frames=%lu  time=%.1fs  enabled=%.0f\n"
		"module v17  effect starts=%lu  refused=%lu\n"
		"wet=%d  runway water=%.0f%%  spray strength=%.0f%%  sim says wet=%d (surface condition %.0f)  raining=%d (precip %d, rate %.1f)  surface type %d (hard=%d)\n"
		"humid=%d  (in cloud=%d, visibility %.0f m, humid_force %.0f)  cloud=%d fog=%d  (fog below %.0f m, fog_force %.0f)\n"
		"on ground=%d  agl=%.1f ft  gs=%.1f kt  ias=%.1f kt  touchdown=%d  engines=%d\n"
		"N1 %.1f / %.1f / %.1f / %.1f %%   reverser %.1f / %.1f / %.1f / %.1f %%\n"
		"aircraft title: %s\nprofile in use: %s\nsnow on the wings (object): %s\n",
		frames, simTime, G.enabled, starts, refused, sim.wet, sim.wetness * 100, sim.wetScale * 100, sim.simWet, sim.surfCond, sim.raining, sim.precip, sim.precipRate,
		sim.surfType, sim.hardSurface, sim.humid, sim.inCloud, sim.visibility, G.humidForce, sim.cloud, sim.fog, G.fogVisibility, G.fogForce, sim.onGround, sim.agl, sim.gs, sim.ias, sim.touchdown, sim.nEng,
		sim.n1[0], sim.n1[1], sim.n1[2], sim.n1[3], sim.rev[0], sim.rev[1], sim.rev[2], sim.rev[3],
		title[0] ? title : "(not read)", profileName[0] ? profileName : "(none - using the general settings)", snowState);
	for (int i = 0; i < 8; i++) if (uvars[i].spec[0])
		n += snprintf(buf + n, sizeof(buf) - n, "v%d = %.3f   (%s)%s\n", i + 1, uvars[i].value, uvars[i].spec, uvars[i].ok ? "" : "  NOT FOUND");
	if (lvarSearch[0]) {
		// Split the search words.
		char words[8][32]; int nw = 0;
		const char* s = lvarSearch;
		while (*s && nw < 8) {
			while (*s == ',' || isSpace(*s)) s++;
			int k = 0;
			while (*s && *s != ',' && !isSpace(*s)) { if (k < 31) words[nw][k++] = *s; s++; }
			words[nw][k] = 0;
			if (k) nw++;
		}
		n += snprintf(buf + n, sizeof(buf) - n, "\nL:vars matching '%s':\n", lvarSearch);
		int shown = 0, misses = 0;
		for (int id = 0; id < 30000 && misses < 500 && shown < 80 && n < (int)sizeof(buf) - 2000; id++) {
			char nm[128];
			if (fsVarsGetLVarName(id, nm, sizeof(nm)) != FS_VAR_ERROR_NONE || !nm[0]) { misses++; continue; }
			misses = 0;
			bool hit = false;
			for (int w = 0; w < nw && !hit; w++) hit = containsNoCase(nm, words[w]);
			if (!hit) continue;
			double r = 0;
			fsVarsLVarGet(id, uNumber, &r);
			n += snprintf(buf + n, sizeof(buf) - n, "  %-48s %.3f\n", nm, r);
			shown++;
		}
		if (!shown) n += snprintf(buf + n, sizeof(buf) - n, "  (none)\n");
	}
	n = statusDimmers(buf, n, (int)sizeof(buf) - 4000);
	n += snprintf(buf + n, sizeof(buf) - n, "\neffects:\n");
	for (int i = 0; i < nDefs && n < (int)sizeof(buf) - 400; i++) {
		const EffectDef& d = defs[i];
		int dials = d.nParams + (d.engineParams ? 2 : 0);
		n += snprintf(buf + n, sizeof(buf) - n, "  %-20s at=%-7s dials=%d%s %s ", d.name, anchorName(d.anchor), dials,
			dials > (int)G.maxDials ? "(TOO MANY: extra not sent)" : "", d.on ? "" : "(switched off)");
		for (int k = 0; k < 4; k++) {
			const Inst& in = inst[i][k];
			if (in.id == FSVFXID_NULL && (in.failures == 0 || in.retry <= 0)) continue; // a failure only shows while it's retrying
			n += snprintf(buf + n, sizeof(buf) - n, " [%d %s (%.1f,%.1f,%.1f)]", k,
				in.id == FSVFXID_NULL ? "FAILED" : in.playing ? "PLAYING" : "stopped", in.off.x, in.off.y, in.off.z);
		}
		n += snprintf(buf + n, sizeof(buf) - n, "\n");
	}
	n += snprintf(buf + n, sizeof(buf) - n, "\nrecent events (oldest first):\n");
	for (int i = 0; i < evtCount && n < (int)sizeof(buf) - 210; i++) {
		int k = (evtNext - evtCount + i + 30) % 30;
		n += snprintf(buf + n, sizeof(buf) - n, "%s", evts[k]);
	}
	FILE* f = fopen("\\work\\status.txt", "wb");
	if (f) { fwrite(buf, 1, (unsigned long)n, f); fclose(f); }
}

// ------------------------------------------------------------------ module callbacks
static double iniTimer = 0, fileTimer = 0;
// v17: the app asks for a live status.txt by changing \work\status_wanted.txt (any content; the time is handy).
// Each change keeps the 1 s refresh going for STATUS_WANT_S; with no asks it's rewritten every STATUS_IDLE_S.
static const double STATUS_WANT_S = 15.0, STATUS_IDLE_S = 10.0;
static double statusWantedFor = 0;
static char lastStatusWant[64] = "";
static bool statusWantedChanged() {
	FILE* f = fopen("\\work\\status_wanted.txt", "rb");
	if (!f) return false;
	char b[64];
	unsigned long n = fread(b, 1, sizeof(b) - 1, f);
	fclose(f);
	b[n] = 0;
	if (streq(b, lastStatusWant)) return false;
	scopy(lastStatusWant, b, sizeof(lastStatusWant));
	return true;
}
// ------------------------------------------------------------------ snow on the wings: our own object, moved every frame
// MSFS has no way for another package to attach a part to someone else's aircraft, so this spawns our own static
// object (title "WhiskeesFX Snow Wings A319" / "... A321", collisions off) and copies the aircraft's position and
// attitude onto it every frame. The model is a thin sheet in the aircraft's own coordinates, so the same pose = on the wing.
static HANDLE hSC = 0;
enum { DEF_POSE = 1, REQ_SNOW_DEL = 99, REQ_SNOW = 100, REQ_DEICE = 110, REQ_FROST = 120 };   // + band index
struct Pose { double lat, lon, alt, pitch, bank, hdg; };
static FsAVarId vLat, vLon, vAlt, vPitch, vBank, vHdg, vTemp, vVelX, vVelY, vVelZ;
static FsUnitId uFtps;
static FsUnitId uRad, uCelsius;
// Two objects: the white snow ("WhiskeesFX Snow Wings A3xx") and, after GSX de-icing, fluid-soaked slush
// ("WhiskeesFX Deiced Wings A3xx"). Neither can turn see-through, so they fade by SINKING into the wing: the patches
// shrink from their edges as they slide under the skin. On the take-off roll they sink between snow_object_shed_kt and
// snow_object_max_kt (published as L:WFX_SNOW_SHED for the blow-off spray), then they are gone for good until the
// aircraft has been parked in falling snow for snow_object_regrow seconds.
struct WingObj { unsigned id = 0; bool pending = false; double retry = 0; char title[64] = ""; DWORD req = 0; double sink = 0; };
// Each covering is 4 spanwise bands (objects "... A319 1".."4", root to tip) so the GSX de-icing spreads outwards.
enum { NBANDS = 4 };
static WingObj objSnow[NBANDS], objDeice[NBANDS], objFrost[NBANDS];
static int forceLvar = -1, gsxLvar = -1, shedLvar = -1, fluidLvar = -1, flexLLvar = -1, flexRLvar = -1;
enum { WC_NONE, WC_SNOW, WC_DEICED, WC_FROST };
static int wingCover = -1;          // -1 = not decided yet (first frame after loading)
static double blend = 0;            // 0 = white snow, 1 = de-iced slush
static double regrow = 0;           // seconds parked in falling snow since it blew off
static double frostGrow = 0;        // seconds parked in the cold (no snow) since the frost went
static int under = WC_NONE;         // what the de-icing fluid replaced: WC_SNOW or WC_FROST
static bool gsxWasActive = false;
static bool movedSinceLoad = false;
static char lastChange[96] = "-";   // why the snow last went away, for status.txt   // false until the aircraft first moves after loading

static void CALLBACK scDispatch(SIMCONNECT_RECV* p, DWORD cb, void* ctx) {
	if (p->dwID == SIMCONNECT_RECV_ID_ASSIGNED_OBJECT_ID) {
		SIMCONNECT_RECV_ASSIGNED_OBJECT_ID* a = (SIMCONNECT_RECV_ASSIGNED_OBJECT_ID*)p;
		DWORD r = a->dwRequestID;
		WingObj* o = (r >= REQ_SNOW && r < REQ_SNOW + NBANDS) ? &objSnow[r - REQ_SNOW] : (r >= REQ_DEICE && r < REQ_DEICE + NBANDS) ? &objDeice[r - REQ_DEICE]
		           : (r >= REQ_FROST && r < REQ_FROST + NBANDS) ? &objFrost[r - REQ_FROST] : nullptr;
		if (o) { o->id = (unsigned)a->dwObjectID; o->pending = false; LOG("wing object spawned (%s), id %u", o->title, o->id); }
	} else if (p->dwID == SIMCONNECT_RECV_ID_EXCEPTION) {
		SIMCONNECT_RECV_EXCEPTION* e = (SIMCONNECT_RECV_EXCEPTION*)p;
		LOG("SimConnect exception %u (send %u, index %u)", (unsigned)e->dwException, (unsigned)e->dwSendID, (unsigned)e->dwIndex);
		for (int k = 0; k < 3 * NBANDS; k++) {
			WingObj* o = k < NBANDS ? &objSnow[k] : k < 2 * NBANDS ? &objDeice[k - NBANDS] : &objFrost[k - 2 * NBANDS];
			if (o->pending) { o->pending = false; o->retry = 15; o->title[0] = 0; scopy(snowState, "spawn refused - is whiskeesfx-aerofx-objects installed and up to date?", sizeof(snowState)); }
		}
	}
}

static void scInit() {
	uRad = fsVarsGetUnitId("Radians");
	uCelsius = fsVarsGetUnitId("Celsius");
	vLat = fsVarsGetAVarId("PLANE LATITUDE");
	vLon = fsVarsGetAVarId("PLANE LONGITUDE");
	vAlt = fsVarsGetAVarId("PLANE ALTITUDE");
	vPitch = fsVarsGetAVarId("PLANE PITCH DEGREES");
	vBank = fsVarsGetAVarId("PLANE BANK DEGREES");
	vHdg = fsVarsGetAVarId("PLANE HEADING DEGREES TRUE");
	vTemp = fsVarsGetAVarId("AMBIENT TEMPERATURE");
	vVelX = fsVarsGetAVarId("VELOCITY WORLD X");   // east (ft/s)
	vVelY = fsVarsGetAVarId("VELOCITY WORLD Y");   // up
	vVelZ = fsVarsGetAVarId("VELOCITY WORLD Z");   // north
	uFtps = fsVarsGetUnitId("Feet per second");
	if (SimConnect_Open(&hSC, "WhiskeesFX AeroFX", nullptr, 0, 0, 0) != S_OK) { hSC = 0; LOG("SimConnect open failed - no snow object"); return; }
	SimConnect_AddToDataDefinition(hSC, DEF_POSE, "PLANE LATITUDE", "radians", SIMCONNECT_DATATYPE_FLOAT64);
	SimConnect_AddToDataDefinition(hSC, DEF_POSE, "PLANE LONGITUDE", "radians", SIMCONNECT_DATATYPE_FLOAT64);
	SimConnect_AddToDataDefinition(hSC, DEF_POSE, "PLANE ALTITUDE", "feet", SIMCONNECT_DATATYPE_FLOAT64);
	SimConnect_AddToDataDefinition(hSC, DEF_POSE, "PLANE PITCH DEGREES", "radians", SIMCONNECT_DATATYPE_FLOAT64);
	SimConnect_AddToDataDefinition(hSC, DEF_POSE, "PLANE BANK DEGREES", "radians", SIMCONNECT_DATATYPE_FLOAT64);
	SimConnect_AddToDataDefinition(hSC, DEF_POSE, "PLANE HEADING DEGREES TRUE", "radians", SIMCONNECT_DATATYPE_FLOAT64);
	SimConnect_CallDispatch(hSC, scDispatch, nullptr);
	LOG("SimConnect open (wing snow objects)");
}

// how far the aircraft moved last frame (smoothed), for placing the objects ahead - see snowLead
static Pose poseStep = {0, 0, 0, 0, 0, 0};
static double wrapPi(double a) { while (a > 3.141592653589793) a -= 6.283185307179586; while (a < -3.141592653589793) a += 6.283185307179586; return a; }
static double angRate[3] = {0, 0, 0};   // pitch, bank, heading rates (rad/s), smoothed
static double dtAvg = 0.016, dtJit = 0;   // frame time and its wobble, for the status
static void trackPose() {
	static Pose prev; static bool have = false;
	static double lastT = -1; double now = simTime;
	double fdt = lastT < 0 ? 0 : now - lastT; lastT = now;
	Pose q;
	q.lat = aget(vLat, uRad); q.lon = aget(vLon, uRad); q.alt = aget(vAlt, uFeet);
	q.pitch = aget(vPitch, uRad); q.bank = aget(vBank, uRad); q.hdg = aget(vHdg, uRad);
	if (have) {
		Pose d = {q.lat - prev.lat, q.lon - prev.lon, q.alt - prev.alt, wrapPi(q.pitch - prev.pitch), wrapPi(q.bank - prev.bank), wrapPi(q.hdg - prev.hdg)};
		// a jump (slew, teleport, pause) is not motion: forget it
		bool jump = __builtin_fabs(d.lat) > 3e-6 || __builtin_fabs(d.lon) > 3e-6 || __builtin_fabs(d.alt) > 30 || __builtin_fabs(d.hdg) > 0.2;
		if (jump) { poseStep = Pose{0, 0, 0, 0, 0, 0}; angRate[0] = angRate[1] = angRate[2] = 0; }
		else if (fdt > 1e-4 && fdt < 0.2) {
			double a = 1 - __builtin_exp(-fdt / 0.12);   // ~0.12 s smoothing of the turn rate
			double r[3] = {d.pitch / fdt, d.bank / fdt, d.hdg / fdt};
			for (int k = 0; k < 3; k++) angRate[k] += (r[k] - angRate[k]) * a;
			dtAvg += (fdt - dtAvg) * 0.05; dtJit += (__builtin_fabs(fdt - dtAvg) - dtJit) * 0.05;
		}
		if (!jump) {
			const double k = 0.5;   // light smoothing: frame times jitter
			poseStep.lat += (d.lat - poseStep.lat) * k; poseStep.lon += (d.lon - poseStep.lon) * k; poseStep.alt += (d.alt - poseStep.alt) * k;
			poseStep.pitch += (d.pitch - poseStep.pitch) * k; poseStep.bank += (d.bank - poseStep.bank) * k; poseStep.hdg += (d.hdg - poseStep.hdg) * k;
		}
	}
	prev = q; have = true;
}

// the aircraft's pose plus the fine-tune offset; sink (m) lowers it into the wing
static Pose aircraftPose(double sink) {
	Pose q;
	q.lat = aget(vLat, uRad); q.lon = aget(vLon, uRad); q.alt = aget(vAlt, uFeet);
	q.pitch = aget(vPitch, uRad); q.bank = aget(vBank, uRad); q.hdg = aget(vHdg, uRad);
	double ms = G.snowLeadMs;
	if (ms != 0) {   // time-based: speed from the sim, turn rate smoothed
		double t = ms / 1000.0, ft = 0.3048;
		double vx = aget(vVelX, uFtps), vy = aget(vVelY, uFtps), vz = aget(vVelZ, uFtps);
		q.lat += vz * ft * t / 6378137.0;
		q.lon += vx * ft * t / (6378137.0 * __builtin_cos(q.lat));
		q.alt += vy * t;
		q.pitch += angRate[0] * t; q.bank += angRate[1] * t; q.hdg = wrapPi(q.hdg + angRate[2] * t);
	}
	double L = G.snowLead;
	if (L != 0) {
		q.lat += poseStep.lat * L; q.lon += poseStep.lon * L; q.alt += poseStep.alt * L;
		q.pitch += poseStep.pitch * L; q.bank += poseStep.bank * L; q.hdg = wrapPi(q.hdg + poseStep.hdg * L);
	}
	if (G.snowDx != 0 || G.snowDz != 0) {   // along the aircraft's axes (heading only - it's a ground effect)
		double sh = __builtin_sin(q.hdg), ch = __builtin_cos(q.hdg);
		double north = G.snowDz * ch - G.snowDx * sh, east = G.snowDz * sh + G.snowDx * ch;
		q.lat += north / 6378137.0;
		q.lon += east / (6378137.0 * __builtin_cos(q.lat));
	}
	q.alt += (G.snowDy - sink) * 3.28084;
	return q;
}

static void objRemove(WingObj& o, const char* why) {
	if (hSC && o.id) { SimConnect_AIRemoveObject(hSC, o.id, REQ_SNOW_DEL); LOG("wing object removed: %s (%s)", o.title, why); }
	o.id = 0; o.pending = false; o.title[0] = 0;
}
static void snowRemove(const char* why) { for (int b = 0; b < NBANDS; b++) { objRemove(objSnow[b], why); objRemove(objDeice[b], why); objRemove(objFrost[b], why); } }

// keep object o on the wing, sunk by sink (m); fully sunk = removed
static void objShow(WingObj& o, const char* title, double sink, bool want) {
	if (!want || sink >= G.snowSinkM - 1e-4) { if (o.id || o.pending) objRemove(o, "faded out"); return; }
	if (o.id && !streq(o.title, title)) objRemove(o, "aircraft changed");
	if (o.retry > 0) return;
	Pose q = aircraftPose(sink);
	if (!o.id) {
		if (!o.pending) {
			SIMCONNECT_DATA_INITPOSITION ip;
			ip.Latitude = q.lat * 57.29577951308232; ip.Longitude = q.lon * 57.29577951308232; ip.Altitude = q.alt;
			ip.Pitch = q.pitch * 57.29577951308232; ip.Bank = q.bank * 57.29577951308232; ip.Heading = q.hdg * 57.29577951308232;
			ip.OnGround = 0; ip.Airspeed = 0;
			if (SimConnect_AICreateSimulatedObject_EX1(hSC, title, "", ip, o.req) == S_OK) { o.pending = true; scopy(o.title, title, sizeof(o.title)); }
			else o.retry = 15;
		}
		return;
	}
	o.sink = sink;
	if ((int)G.snowSync == 0) SimConnect_SetDataOnSimObject(hSC, DEF_POSE, o.id, 0, 0, sizeof(Pose), &q);
}

// Move every wing object onto the aircraft. Runs once a frame from the callback chosen by snow_object_sync.
static void poseAll() {
	if (!hSC) return;
	trackPose();
	for (int k = 0; k < 3 * NBANDS; k++) {
		WingObj* o = k < NBANDS ? &objSnow[k] : k < 2 * NBANDS ? &objDeice[k - NBANDS] : &objFrost[k - 2 * NBANDS];
		if (!o->id) continue;
		Pose q = aircraftPose(o->sink);
		SimConnect_SetDataOnSimObject(hSC, DEF_POSE, o->id, 0, 0, sizeof(Pose), &q);
	}
}
static void poseFrom(int slot) { int m = (int)G.snowSync; if (m < 0 || m > 3) m = 1; if (m == slot) poseAll(); }
extern "C" MSFS_CALLBACK void module_post_sim_physics_update(float) { poseFrom(1); }
extern "C" MSFS_CALLBACK void module_pre_sim_physics_update(float) { poseFrom(2); }
extern "C" MSFS_CALLBACK void module_post_sim_systems_update(float) { poseFrom(3); }

static void snowUpdate(double dt) {
	if (!hSC) { scopy(snowState, "no SimConnect", sizeof(snowState)); return; }
	if ((int)G.snowSync == 0) trackPose();
	static bool reqInit = false;
	if (!reqInit) { for (int b = 0; b < NBANDS; b++) { objSnow[b].req = REQ_SNOW + b; objDeice[b].req = REQ_DEICE + b; objFrost[b].req = REQ_FROST + b; } reqInit = true; }
	for (int b = 0; b < NBANDS; b++) {
		if (objSnow[b].retry > 0) objSnow[b].retry -= dt;
		if (objDeice[b].retry > 0) objDeice[b].retry -= dt;
		if (objFrost[b].retry > 0) objFrost[b].retry -= dt;
	}
	const char* variant = nullptr;   // "A319" (also the A320), "A321", "B738", "B37M", "B777", "A350" or "L101"
	if (containsNoCase(title, "Fenix") || containsNoCase(title, "FNX")) {
		if (containsNoCase(title, "A321")) variant = "A321";
		else if (containsNoCase(title, "A319") || containsNoCase(title, "A320")) variant = "A319";
	} else if (containsNoCase(title, "737-800")) {
		variant = "B738";   // 4 Dec: PMDG 737-800, every version (same wing; our own surface, no tailplane)
	} else if (containsNoCase(title, "737-MAX8") || containsNoCase(title, "737 MAX")) {
		variant = "B37M";   // 5 Dec: iFly 737 MAX 8 (and the 8200); surface from our own drawing
	} else if (containsNoCase(title, "777-300ER") || containsNoCase(title, "777F")) {
		variant = "B777";   // 5 Dec: PMDG 777-300ER and 777F - the same wing in the same place on both models
	} else if (containsNoCase(title, "A350-900") || containsNoCase(title, "A350-1000") || containsNoCase(title, "A359") || containsNoCase(title, "A35K")) {
		variant = "A350";   // 5 Dec: iniBuilds A350-900 and -1000 - the same wing in the same place on both models
	} else if (containsNoCase(title, "L1011") || containsNoCase(title, "L-1011") || containsNoCase(title, "TriStar")) {
		variant = "L101";   // 21 Dec: iniBuilds L-1011-500 TriStar, every preset; surface from our own drawing
	}
	if (forceLvar < 0) forceLvar = (int)fsVarsRegisterLVar("WFX_SNOW_FORCE");
	if (gsxLvar < 0) gsxLvar = (int)fsVarsRegisterLVar("FSDT_GSX_DEICING_STATE");
	if (shedLvar < 0) shedLvar = (int)fsVarsRegisterLVar("WFX_SNOW_SHED");
	double force = 0, gsx = 0;
	if (forceLvar >= 0) fsVarsLVarGet(forceLvar, uNumber, &force);
	if (gsxLvar >= 0) fsVarsLVarGet(gsxLvar, uNumber, &gsx);
	double temp = aget(vTemp, uCelsius);
	bool snowing = (sim.precip & 8) != 0, cold = temp < G.snowTempC;
	bool frosty = G.frostObject > 0 && ((temp < G.frostTempC && !snowing) || G.frostForce > 0);   // frost forms (no snow falling on it)
	if (G.frostForce > 0 && wingCover == WC_NONE && sim.onGround && sim.gs < 1) { wingCover = WC_FROST; LOG("frost on the wings (frost_force)"); }
	bool gsxActive = G.deiceObject > 0 && ((int)(gsx + 0.5) == 5 || G.deiceForce > 0);   // 5 = de-icing being performed

	// what is on the wing
	static double sinceLoad = 0; sinceLoad += dt;
	// 3 Dec: the module starts with the sim, not the flight - restart the "just loaded" window whenever the aircraft
	// (title) changes, so sitting in the menus doesn't count as having moved.
	static char loadedTitle[sizeof(title)] = "";
	static double lastLat = 0, lastLon = 0; static bool havePos = false;
	double la = aget(vLat, uRad), lo = aget(vLon, uRad);
	bool jumped = havePos && (__builtin_fabs(la - lastLat) + __builtin_fabs(lo - lastLon) * __builtin_cos(la)) * 6378137.0 > 1000;   // > 1 km in a frame: a flight was loaded
	lastLat = la; lastLon = lo; havePos = true;
	if (!streq(loadedTitle, title) || jumped) {
		if (jumped) LOG("aircraft moved > 1 km in one frame: treating as a new flight");
		scopy(loadedTitle, title, sizeof(loadedTitle));
		sinceLoad = 0; movedSinceLoad = false;
		if (wingCover > WC_NONE) { wingCover = WC_NONE; blend = 0; regrow = 0; frostGrow = 0; under = WC_NONE; }
	}
	if (force > 0 && wingCover != WC_DEICED) wingCover = WC_SNOW;
	// Loading in: the sim's weather/ground state settles over the first seconds, so until the aircraft first moves
	// (> 5 kt or airborne) snow appears as soon as it's on the ground, cold and snowing - no waiting to build up.
	if (wingCover < 0) wingCover = WC_NONE;
	// "moved" = really rolling or flying, after the first 30 s (while loading the sim briefly reports not on ground)
	if (sinceLoad > 30 && (sim.gs > 5 || (!sim.onGround && sim.agl > 50))) movedSinceLoad = true;
	if (!movedSinceLoad && wingCover == WC_NONE && sim.onGround && cold && snowing) { wingCover = WC_SNOW; LOG("snow on the wings (loaded in snow)"); }
	if (!movedSinceLoad && wingCover == WC_NONE && sim.onGround && frosty) { wingCover = WC_FROST; LOG("frost on the wings (loaded in the cold)"); }
	// airborne / thawed for a few seconds (not a one-frame glitch): clean wings, start again
	static double clearFor = 0;
	bool clearNow = (!sim.onGround && sim.agl > 50) || (G.frostForce <= 0 && G.deiceForce <= 0 && temp > (wingCover == WC_FROST || (wingCover == WC_DEICED && under == WC_FROST) ? G.frostTempC : G.snowTempC) + 1);
	clearFor = clearNow ? clearFor + dt : 0;
	if (clearFor > 3) {
		if (wingCover != WC_NONE) {
			snprintf(lastChange, sizeof(lastChange), "cleared at %.0fs: %s (agl %.0f ft, %.1f C)", sinceLoad, !sim.onGround ? "airborne" : "warm", sim.agl, temp);
			LOG("wing snow %s", lastChange);
		}
		wingCover = WC_NONE; regrow = 0; frostGrow = 0; blend = 0;
	}
	if ((wingCover == WC_NONE || wingCover == WC_FROST) && sim.onGround && cold && snowing && sim.gs < 1) {
		regrow += dt;
		if (regrow >= G.snowRegrowS) { wingCover = WC_SNOW; regrow = 0; LOG("snow has built up on the wings again"); }
	}
	if (wingCover == WC_NONE && sim.onGround && frosty && sim.gs < 1) {
		frostGrow += dt;
		if (frostGrow >= G.frostRegrowS) { wingCover = WC_FROST; frostGrow = 0; LOG("frost has formed on the wings again"); }
	} else if (wingCover != WC_NONE || !frosty) frostGrow = 0;
	if (wingCover == WC_SNOW || wingCover == WC_FROST) under = wingCover;
	else if (wingCover == WC_NONE) under = WC_NONE;
	if (gsxActive && sim.onGround && (cold || frosty)) {          // the trucks are spraying: snow -> soaked slush
		if (!gsxWasActive) LOG("GSX de-icing: fluid on the wings");
		wingCover = WC_DEICED;
		static double sprayed = 0;
		sprayed = gsxWasActive ? sprayed + dt : 0;
		if (sprayed >= G.deiceDelayS) blend = __builtin_fmin(1.0, blend + dt / __builtin_fmax(1.0, G.deiceBlendS));
	} else if (wingCover == WC_DEICED) blend = 1;
	gsxWasActive = gsxActive;

	// take-off roll: thin out / blow off between shed_kt and max_kt
	double shed = 0;
	if (wingCover != WC_NONE && sim.onGround && force <= 0) {
		shed = (sim.gs - G.snowShedKt) / __builtin_fmax(1.0, G.snowMaxKt - G.snowShedKt);
		if (shed >= 1) {
			snprintf(lastChange, sizeof(lastChange), "blown off at %.0fs, %.0f kt", sinceLoad, sim.gs);
			LOG("wing snow %s", lastChange); wingCover = WC_NONE; regrow = 0; frostGrow = 0; blend = 0; shed = 0; under = WC_NONE;
		}
		shed = __builtin_fmax(0.0, shed);
	}
	bool spray = wingCover == WC_SNOW || (wingCover == WC_DEICED && under != WC_FROST);   // frost is too thin to blow off as spray
	if (shedLvar >= 0) fsVarsLVarSet(shedLvar, uNumber, spray ? shed * (2 - shed) : 0);   // eases in quickly
	if (fluidLvar < 0) fluidLvar = (int)fsVarsRegisterLVar("WFX_WING_FLUID");
	if (fluidLvar >= 0) fsVarsLVarSet(fluidLvar, uNumber, wingCover == WC_DEICED ? 1 : 0);   // de-icing fluid on the wing

	// hidden while moving (see moveKt): 0 = shown, 1 = fully sunk away
	static double moveHide = 0, stoppedFor = 0;
	double mf = __builtin_fmax(0.5, G.moveFadeS);
	bool moving = G.moveKt > 0 && sim.gs > G.moveKt;
	stoppedFor = (sim.onGround && sim.gs < __builtin_fmin(1.0, G.moveKt * 0.5)) ? stoppedFor + dt : 0;
	if (moving) moveHide = __builtin_fmin(1.0, moveHide + dt / mf);
	else if (G.moveKt <= 0 || wingCover == WC_NONE || gsxActive || (stoppedFor >= G.moveReturnS && temp < G.frostTempC))
		moveHide = __builtin_fmax(0.0, moveHide - dt / mf);   // back after a long stop in the cold (or nothing to hide)
	bool on = variant && G.enabled > 0 && G.snowObject > 0 && wingCover != WC_NONE;
	bool onFrost = variant && G.enabled > 0 && G.frostObject > 0 && wingCover != WC_NONE;
	int white = wingCover == WC_DEICED ? under : wingCover;   // the white covering showing (fading out while de-icing)
	double S = G.snowSinkM;
	int nSnow = 0, nDeice = 0, nFrost = 0;
	for (int b = 0; b < NBANDS; b++) {
		// band b changes over its own slice of the blend, root first; slices overlap so it flows outwards
		const double w = 0.4;
		double p = __builtin_fmin(1.0, __builtin_fmax(0.0, (blend - b * (1 - w) / (NBANDS - 1)) / w));
		if (wingCover != WC_DEICED) p = 0;
		char tSnow[64], tDeice[64], tFrost[64];
		snprintf(tSnow, sizeof(tSnow), "WhiskeesFX Snow Wings %s %d", variant ? variant : "", b + 1);
		snprintf(tDeice, sizeof(tDeice), "WhiskeesFX Deiced Wings %s %d", variant ? variant : "", b + 1);
		snprintf(tFrost, sizeof(tFrost), "WhiskeesFX Frost Wings %s %d", variant ? variant : "", b + 1);
		double mh = S * moveHide;
		objShow(objSnow[b], tSnow, __builtin_fmin(S, S * p + S * shed + mh), on && white == WC_SNOW && p < 1);
		objShow(objFrost[b], tFrost, __builtin_fmin(S, S * p + S * shed + mh), onFrost && white == WC_FROST && p < 1);
		objShow(objDeice[b], tDeice, __builtin_fmin(S, S * (1 - p) + S * shed + mh), on && wingCover == WC_DEICED);
		nSnow += objSnow[b].id != 0; nDeice += objDeice[b].id != 0; nFrost += objFrost[b].id != 0;
	}

	// the Fenix wing flex (0..100; our objects are shaped for 25) - shown in the status to check the fit
	if (flexLLvar < 0) flexLLvar = (int)fsVarsRegisterLVar("A320_Wing_Flex_L");
	if (flexRLvar < 0) flexRLvar = (int)fsVarsRegisterLVar("A320_Wing_Flex_R");
	double flexL = -1, flexR = -1;
	if (flexLLvar >= 0) fsVarsLVarGet(flexLLvar, uNumber, &flexL);
	if (flexRLvar >= 0) fsVarsLVarGet(flexRLvar, uNumber, &flexR);
	static const char* names[] = {"none", "snow", "de-iced slush", "frost"};
	if (!variant) snprintf(snowState, sizeof(snowState), "off (aircraft not supported)");
	else snprintf(snowState, sizeof(snowState), "%s on the wings; blend %.2f shed %.2f; %.1f C snowing %d; GSX de-ice %.0f; regrow %.0f/%.0f s; frost %.0f/%.0f s; objects snow %d/4 frost %d/4 fluid %d/4; wing flex L %.1f R %.1f; hidden (moving) %.0f%%; frame %.1f ms +-%.1f; last: %s",
	              names[wingCover < 0 ? 0 : wingCover], blend, shed, temp, snowing ? 1 : 0, gsx, regrow, G.snowRegrowS, frostGrow, G.frostRegrowS, nSnow, nFrost, nDeice, flexL, flexR, moveHide * 100, dtAvg * 1000, dtJit * 1000, lastChange);
}


extern "C" MSFS_CALLBACK void module_init(void) {
	uBool = fsVarsGetUnitId("Bool");
	uFeet = fsVarsGetUnitId("Feet");
	uEnum = fsVarsGetUnitId("Enum");
	uKnots = fsVarsGetUnitId("Knots");
	uPercent = fsVarsGetUnitId("Percent");
	uNumber = fsVarsGetUnitId("Number");
	uMmh = fsVarsGetUnitId("Millimeters of water");
	vOnGround = fsVarsGetAVarId("SIM ON GROUND");
	vAgl = fsVarsGetAVarId("PLANE ALT ABOVE GROUND MINUS CG");
	vSurfCond = fsVarsGetAVarId("SURFACE CONDITION");
	vSurfType = fsVarsGetAVarId("SURFACE TYPE");
	vGs = fsVarsGetAVarId("GROUND VELOCITY");
	vIas = fsVarsGetAVarId("AIRSPEED INDICATED");
	vN1 = fsVarsGetAVarId("TURB ENG N1");
	vRev = fsVarsGetAVarId("TURB ENG REVERSE NOZZLE PERCENT");
	vPrecipState = fsVarsGetAVarId("AMBIENT PRECIP STATE");
	vPrecipRate = fsVarsGetAVarId("AMBIENT PRECIP RATE");
	vInCloud = fsVarsGetAVarId("AMBIENT IN CLOUD");
	vVis = fsVarsGetAVarId("AMBIENT VISIBILITY");
	uBool = fsVarsGetUnitId("Bool");
	uMeters = fsVarsGetUnitId("Meters");
	vNumEng = fsVarsGetAVarId("NUMBER OF ENGINES");
	uString = fsVarsGetUnitId("String");
	vTitle = fsVarsGetAVarId("TITLE");
	scInit();
	vPot = fsVarsGetAVarId("LIGHT POTENTIOMETER");
	readTitle();
	LOG("module loaded");
	loadIni();
	writeStatus();
}

extern "C" MSFS_CALLBACK void module_deinit(void) {
	for (int i = 0; i < nDims; i++) restoreDimmer(dims[i]);
	stopAll(true);
	snowRemove("module unloading");
	if (hSC) { SimConnect_Close(hSC); hSC = 0; }
}

extern "C" MSFS_CALLBACK void module_late_update(float dTime) {
	double dt = dTime > 0 && dTime < 1 ? dTime : 0.016;
	simTime += dt;
	frames++;
	iniTimer -= dt;
	snowUpdate(dt);   // before the enabled check: it removes itself when effects are paused
	titleTimer -= dt;
	if (titleTimer <= 0) { titleTimer = 5.0; readTitle(); }
	if (iniTimer <= 0) { iniTimer = 2.0; loadIni(); }
	fileTimer -= dt;
	statusWantedFor -= dt;
	if (fileTimer <= 0) { fileTimer = statusWantedFor > 0 ? 1.0 : STATUS_IDLE_S; writeStatus(); }

	readSim(dt);

	// Live light dimmers run even when the effects are switched off (they're LightingFX, not VisualFX).
	static double lightsTimer = 0;
	lightsTimer -= dt;
	if (lightsTimer <= 0) {
		lightsTimer = 2.0;   // v17: was every 0.5 s
		loadLights();
		if (statusWantedChanged()) {   // the app is showing live status: refresh now, then every second
			if (statusWantedFor <= 0) fileTimer = 0;
			statusWantedFor = STATUS_WANT_S;
		}
	}
	driveDimmers(dt);

	// Definitions may have been reordered/removed: free rows that now hold a different effect.
	for (int i = 0; i < MAX_DEFS; i++) {
		const char* want = i < nDefs ? defs[i].name : "";
		if (!streq(instName[i], want)) {
			for (int k = 0; k < 4; k++) stopInst(inst[i][k], true);
			scopy(instName[i], want, sizeof(instName[i]));
		}
	}
	if (G.enabled <= 0) { stopAll(false); return; }

	startBudget = STARTS_PER_FRAME;
	for (int i = 0; i < nDefs; i++) {
		const EffectDef& d = defs[i];
		const double* o = d.off;
		switch (d.anchor) {
		case A_REF:
			driveInst(i, 0, inst[i][0], d, d.on && evalConds(d, -1), FsVec3d{o[0], o[1], o[2]}, -1, dt, false);
			break;
		case A_ENGINES:
		case A_INNER:
		case A_OUTER: {
			bool four = sim.nEng >= 4;
			for (int e = 0; e < 4; e++) {
				bool outer = four && (e == 0 || e == 3);
				bool exists = four || e < 2;
				if (d.anchor == A_INNER && outer) exists = false;
				if (d.anchor == A_OUTER && !outer) exists = false;
				bool left = four ? e < 2 : e == 0;
				double side = left ? -1 : 1;
				double ex = outer ? G.outerX : G.engineX, ey = outer ? G.outerY : G.engineY, ez = outer ? G.outerZ : G.engineZ;
				FsVec3d p = {side * (ex + o[0]), ey + o[1], ez + o[2]};
				driveInst(i, e, inst[i][e], d, exists && d.on && sim.nEng > e && evalConds(d, e), p, e, dt, !left);
			}
			break;
		}
		case A_MAINS:
		case A_WHEELS:
			for (int w = 0; w < 2; w++) {
				double side = w == 0 ? -1 : 1;
				FsVec3d p = {side * (G.mainX + o[0]), G.groundY + o[1], G.mainZ + o[2]};
				driveInst(i, w, inst[i][w], d, d.on && evalConds(d, -1), p, -1, dt, w != 0);
			}
			if (d.anchor == A_MAINS) break;
			goto nose_wheel;   // wheels = mains + nose (v10 fix: A_SIDES had been inserted into this fall-through)
		case A_SIDES:
			for (int w = 0; w < 2; w++) {
				double side = w == 0 ? -1 : 1;
				FsVec3d p = {side * o[0], o[1], o[2]};
				driveInst(i, w, inst[i][w], d, d.on && evalConds(d, -1), p, -1, dt, w != 0);
			}
			break;
		case A_NOSE: nose_wheel: {
			FsVec3d p = {o[0], G.groundY + o[1], G.noseZ + o[2]};
			driveInst(i, 2, inst[i][2], d, d.on && evalConds(d, -1), p, -1, dt, false);
			break;
		}
		}
	}
}
