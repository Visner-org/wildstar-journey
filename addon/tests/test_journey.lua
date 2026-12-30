-- Runs the add-on against a pretend WildStar: luajit addon/tests/test_journey.lua
-- (from the project's main folder; Lua 5.1 works too)
package.preload.Apollo = function() return true end
package.preload.GameLib = package.preload.Apollo
local addon, handlers, chat = nil, {}, {}
Apollo = { RegisterAddon = function(a) addon = a end,
	RegisterEventHandler = function(e, h, o) assert(type(o[h]) == "function", h) handlers[e] = h end,
	RegisterSlashCommand = function(_, h, o) assert(type(o[h]) == "function") handlers.slash = h end }
local player   -- nil until the character is in the world
Quest = { QuestState_Completed = 4 }
ApolloTimer = { Create = function() return { Stop = function() stopped = true end } end }
GameLib = { CodeEnumAddonSaveLevel = { Account = 1, Character = 3 },
	CodeEnumRace = { Human = 1, Aurin = 4 }, CodeEnumClass = { Warrior = 1, Stalker = 5 },
	GetPlayerUnit = function() return player end, GetRealmName = function() return "Realm" end }
ChatSystemLib = { ChatChannel_Command = 1, PostOnChannel = function(kind, t) assert(kind == 1, "wrong chat type") chat[#chat + 1] = t end }
local function unit(name, id, me, dead) return {
	GetName = function() return name end, GetId = function() return id end,
	IsThePlayer = function() return me end, IsDead = function() return dead end,
	GetType = function() return me and "Player" or "NonPlayer" end,
	GetRank = function() return 5 end, GetMaxHealth = function() return 900 end } end
local listed
Event_FireGenericEvent = function(e, name, data) assert(e == "InterfaceMenuList_NewAddOn") listed = { name, data[1] } end
dofile("addon/Journey/Journey.lua")
local function fire(e, ...) addon[handlers[e]](addon, ...) end
addon:OnLoad()
assert(listed[1] == "Journey" and handlers[listed[2]] == "OpenShare")
local me, boss = unit("Me", 1, true), unit("Big; Boss", 2, false, true)
fire("UnitEnteredCombat", boss, true) fire("UnitEnteredCombat", me, true) fire("UnitEnteredCombat", me, true)
fire("CombatLogDamage", { unitCaster = me, unitTarget = boss, nDamageAmount = 40 })
fire("CombatLogDamage", { unitCaster = me, unitTarget = boss, nDamageAmount = 2, bTargetKilled = true })
fire("CombatLogDeath", { unitCaster = me })
local rival = unit("Rival", 3, false) rival.GetType = function() return "Player" end
fire("CombatLogDamage", { unitCaster = me, unitTarget = rival, nDamageAmount = 0, bTargetKilled = true })
fire("CombatLogDamage", { unitCaster = rival, unitTarget = boss, nDamageAmount = 0, bTargetKilled = true })
fire("CombatLogDeath", { unitCaster = rival })
fire("UnitEnteredCombat", boss, false) fire("UnitEnteredCombat", me, false)
fire("UnitEnteredCombat", nil, true) fire("CombatLogDamage") fire("CombatLogDeath") -- odd input
fire("SubZoneChanged", 7, "Everstar Grove") fire("PublicEventStart", unit("Run")) fire("PublicEventEnd", unit("Run"), 1)
fire("MatchEntered") fire("MatchExited") fire("MatchFinished") fire("slash", "fn", "") fire("slash", "fn", "mark")
fire("UnitEnteredCombat", me, true) fire("ChangeWorld")
fire("CharacterCreated") assert(not addon.who)
player = unit("Me", 1, true)
player.GetRaceId = function() return 4 end player.GetClassId = function() return 5 end
player.GetLevel = function() return 3 end
fire("CharacterCreated") fire("CharacterCreated") assert(stopped)
fire("PlayerLevelChange", 4) fire("UnitLevelChanged", player, 4) fire("UnitLevelChanged", boss, 9)
local quest = { GetTitle = function() return "Into the Grove" end }
fire("QuestStateChanged", quest, 2) fire("QuestStateChanged", quest, 4) fire("QuestStateChanged", quest, 4)
fire("AchievementUpdated", { IsComplete = function() return false end, GetName = function() return "No" end })
fire("AchievementGranted", { IsComplete = function() return true end, GetName = function() return "Yes" end })
fire("PathLevelUp", 2) fire("ChallengeCompleted", 1) fire("ChallengeCompleted", 410, "Flitterfly Chaser Complete!", "", 8000)
fire("UnitEnteredCombat", { GetId = function() return 77 end, GetName = function() return "Somebody" end, GetType = function() return "Player" end }, true)
fire("PlayerTitleChange") fire("QuestStateChanged")
local text = table.concat(addon.lines, "\n") print(text) print(table.concat(chat, "\n"))
assert(text:find("end;fight 1 hits 4 damage 42", 1, true)) assert(text:find("kill;Big  Boss by Me", 1, true))
assert(text:find("death;Me (me)", 1, true)) assert(text:find("fight 2 left the world", 1, true))
local function count(s) local n, at = 0, 1 while true do local a, b = text:find(s, at, true) if not a then return n end n, at = n + 1, b + 1 end end
assert(count(";who;Me | Aurin | Stalker | Realm | level 3") == 1) assert(count(";level;4") == 1)
assert(count(";challenge;Flitterfly Chaser") == 1 and count("Complete!") == count(";shape;ChallengeCompleted.*Complete!") and count("Somebody") == 0)
assert(count(";quest;Into the Grove") == 1 and count(";achievement;Yes") == 1 and count(";achievement;No") == 0)
assert(count(";kill;a player by Me") == 1 and count(";kill;Big  Boss by a player") == 1)
assert(count(";death;a player") == 1 and count("Rival") == 0)
for _, l in ipairs(addon.lines) do assert(l:match("^%d+;[%w-]+;[^;]*$"), l) end
assert(addon:OnSave(3) == nil)
local saved = addon:OnSave(1) local n = #addon.lines
assert(addon.lines[n]:match(";save;4$"))
assert(addon.lines[n - 1]:find(";who;Me | Aurin | Stalker | Realm | level 4", 1, true))
local fresh = getmetatable(addon):new() fresh:Note("load", "x") fresh:OnRestore(1, saved)
assert(#fresh.lines == n + 1 and fresh.lines[n + 1]:find("load"))
for i = 1, 7000 do fresh:Note("x", i) end assert(#fresh.lines == 6000)
-- /fn copy
local copied, form, shown, gone
GameLib.CodeEnumConfirmButtonType = { CopyToClipboard = 7 }
XmlDoc = { CreateFromTable = function(t) assert(t.__XmlNode == "Forms") form = t return t end }
Apollo.LoadForm = function(_, name, _, o)
	local function check(node)
		for _, c in ipairs(node) do check(c) end
		if node.__XmlNode == "Event" then assert(type(o[node.Function]) == "function") end
	end
	check(form) assert(form[1].Name == name)
	return { Show = function() shown = true end, Destroy = function() gone = true end,
		FindChild = function(_, child) return { SetText = function() end,
			SetActionData = function(_, kind, t) assert(child == "Copy" and kind == 7) copied = t end } end }
end
local old = getmetatable(addon):new()
old.lines = { "1700000000;load;0.2.2", "1700000001;who;Me | Aurin | Stalker | Realm | level 3", "1700000002;shape;x",
	"1700000003;foe;Rival id 9 rank 3 type Player level 3 health 9", "1700000004;kill;Rival by Me",
	"1700000005;foe;Bug id 8 rank 1 type NonPlayer level 3 health 9", "1700000006;kill;Bug by Me", "1700000007;kill;Bug by Rival",
	"1700000008;death;Rival", "1700000009;death;Me (me)" }
old:OnSlash(nil, "copy")
assert(shown and copied == "Journey 1\n1700000000;load;0.2.2\n1700000001;who;Me | Aurin | Stalker | Realm | level 3\n"
	.. "1700000005;foe;Bug id 8 rank 1 type NonPlayer level 3 health 9\n1700000006;kill;Bug by Me\n1700000007;kill;Bug by ?\n1700000009;death;Me (me)\n", copied)
old:OnCloseCopy() assert(gone and old.copyWindow == nil)
Apollo.LoadForm = function() error("no") end old:OnSlash(nil, "copy") assert(chat[#chat]:find("couldn't open"))
-- /journey share: nothing about the character until it's ticked
local window, checks = nil, {}
Apollo.LoadForm = function(_, name, _, o)
	local function walk(node)
		for _, c in ipairs(node) do walk(c) end
		if node.__XmlNode == "Event" then assert(type(o[node.Function]) == "function") end
	end
	walk(form)
	window = { Show = function() end, Destroy = function() window = nil end,
		FindChild = function(_, child) return { SetCheck = function(_, v) checks[child] = v end,
			IsChecked = function() return checks[child] end } end }
	return window
end
GameLib.CodeEnumEquippedItems = { Head = 2, WeaponPrimary = 16 }
local function item(slot, name) return { GetSlot = function() return slot end, GetName = function() return name end, GetItemQuality = function() return 3 end } end
player.GetEquippedItems = function() return { item(2, "Cap"), item(16, "Claws; sharp"), item(99, "Bag") } end
AbilityBook = { GetAbilitiesList = function() return { { nId = 5, strName = "Shred", nCurrentTier = 2 }, { nId = 6, strName = "Unused" } } end,
	GetCurrentSpec = function() return 1 end, CodeEnumEldanAvailability = { Activated = 2 },
	GetEldanAugmentationData = function() return { tAugments = { { strTitle = "Critical Hit I", eEldanAvailability = 2 }, { strTitle = "Not picked", eEldanAvailability = 3 } } } end }
ActionSetLib = { GetCurrentActionSet = function() return { 5, 0 } end }
local share = getmetatable(addon):new()
share:Snapshot() assert(next(share.me) == nil, "nothing before the question")
share:OnAsk() assert(window and share.asked and not checks.gear and not checks.build and not checks.list)
share:Snapshot() assert(#share.me.Me == 1 and share.me.Me[1]:match("^%d+;me;Me|Stalker|3|$"), share.me.Me[1])
checks.gear, checks.build = true, true share:OnSaveShare() assert(not window)
local got = table.concat(share.me.Me, "\n"):gsub("%d+;", "")
assert(got == "me;Me|Stalker|3|gb\nme-gear;Weapon|3|Claws  sharp\nme-gear;Head|3|Cap\nme-skill;2|Shred\nme-amp;Critical Hit I", got)
player.GetEquippedItems = function() return {} end share:Snapshot() assert(#share.me.Me == 5, "logging out keeps the gear")
local again = getmetatable(addon):new() again:OnRestore(1, share:OnSave(1))
assert(again.asked and again.share.gear and not again.share.list and again.me.Me)
again:OnSlash(nil, "share") assert(checks.gear and not checks.list)
checks.gear, checks.build = false, false again:OnSaveShare() assert(#again.me.Me == 1, "unticked: only the header")
print("share ok")
print("ALL OK")
