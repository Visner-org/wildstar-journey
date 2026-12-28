-- Fight Notes, an add-on for WildStar: writes down fights, deaths, places, dungeon events and milestones
-- (levels, quests, achievements) with the real clock time. The game saves them at logout or /reloadui.
-- Lines are "time;kind;text", and other programs read them: keep that the same.
-- Copyright (C) 2026 Visner-org. GPL-3.0-or-later, see LICENSE.
--
-- /fn shows the counts, /fn mark adds a note by hand.

require "Apollo"
require "GameLib"
pcall(require, "Quest")
pcall(require, "ApolloTimer")

local FightNotes = {}
FightNotes.__index = FightNotes

local VERSION = "0.2.3"   -- toc.xml's
local MAX_LINES = 6000

local function call(obj, method)
	if obj == nil then return nil end
	local ok, value = pcall(function() return obj[method](obj) end)
	if ok then return value end
	return nil
end

-- The name of an enum's value: CodeEnumClass.Stalker's number -> "Stalker".
local function enum(name, value)
	local ok, found = pcall(function()
		for key, number in pairs(GameLib[name]) do
			if number == value then return key end
		end
	end)
	return ok and found or tostring(value)
end

local function clean(value)
	return (tostring(value == nil and "?" or value):gsub("[;%c]", " "))
end

-- A unit's name for a note. Other players' names are never written down.
local function named(unit)
	if call(unit, "GetType") == "Player" and not call(unit, "IsThePlayer") then return "a player" end
	return clean(call(unit, "GetName"))
end

local function say(text)
	text = "Fight Notes: " .. text
	local ok = pcall(function()
		ChatSystemLib.PostOnChannel(ChatSystemLib.ChatChannel_System, text, "")
	end)
	if not ok then pcall(Print, text) end
end

function FightNotes:new()
	return setmetatable({ lines = {}, shapes = {}, foes = {}, done = {}, fights = 0, fight = nil }, self)
end

function FightNotes:Init()
	Apollo.RegisterAddon(self, false, "", {})
end

function FightNotes:Note(kind, text)
	self.lines[#self.lines + 1] = os.time() .. ";" .. kind .. ";" .. clean(text)
	if #self.lines > MAX_LINES then table.remove(self.lines, 1) end
end

-- What an event hands over, noted once for each event: shows what this server really sends.
function FightNotes:Shape(event, ...)
	if self.shapes[event] then return end
	self.shapes[event] = true
	local out = {}
	for i = 1, select("#", ...) do
		local arg = select(i, ...)
		if type(arg) == "table" then
			local keys = {}
			for key, value in pairs(arg) do keys[#keys + 1] = tostring(key) .. "=" .. type(value) end
			table.sort(keys)
			out[#out + 1] = "{" .. table.concat(keys, " ") .. "}"
		else
			out[#out + 1] = type(arg) .. ":" .. tostring(arg)
		end
	end
	self:Note("shape", event .. " " .. table.concat(out, ", "))
end

function FightNotes:OnLoad()
	for event, handler in pairs({
		UnitEnteredCombat = "OnUnitEnteredCombat",
		CombatLogDamage = "OnDamage",
		CombatLogDeath = "OnDeath",
		ChangeWorld = "OnChangeWorld",
		SubZoneChanged = "OnSubZone",
		MatchEntered = "OnMatchEntered",
		MatchExited = "OnMatchExited",
		MatchFinished = "OnMatchFinished",
		PublicEventStart = "OnPublicEventStart",
		PublicEventEnd = "OnPublicEventEnd",
		CharacterCreated = "OnCharacter",
		PlayerLevelChange = "OnLevel",
		UnitLevelChanged = "OnUnitLevel",
		PathLevelUp = "OnPathLevel",
		QuestStateChanged = "OnQuest",
		AchievementGranted = "OnAchievement",
		AchievementUpdated = "OnAchievement",
		ChallengeCompleted = "OnChallenge",
		PlayerTitleChange = "OnTitle",
	}) do
		Apollo.RegisterEventHandler(event, handler, self)
	end
	Apollo.RegisterSlashCommand("fn", "OnSlash", self)
	self:Note("load", VERSION)
	-- After /reloadui the character is there already, or a moment later.
	pcall(function() self.timer = ApolloTimer.Create(1, true, "OnCharacter", self) end)
	self:OnCharacter()
	-- The chat isn't ready to show anything yet.
	pcall(function() self.hello = ApolloTimer.Create(5, false, "OnHello", self) end)
end

function FightNotes:OnHello()
	say("on. Type /fn to check it.")
end

-- Whose notes these are: the lines after it, up to the next one, are this character's.
function FightNotes:OnCharacter()
	if self.who then return end
	local ok, me = pcall(GameLib.GetPlayerUnit)
	local name = ok and call(me, "GetName")
	if not name or name == "" then return end
	local realmOk, realm = pcall(GameLib.GetRealmName)
	self.who, self.level = name, call(me, "GetLevel")
	self.about = string.format("%s | %s | %s | %s | level ", clean(name),
		clean(enum("CodeEnumRace", call(me, "GetRaceId"))),
		clean(enum("CodeEnumClass", call(me, "GetClassId"))),
		clean(realmOk and realm or "?"))
	self:Note("who", self.about .. clean(self.level))
	if self.timer then pcall(function() self.timer:Stop() end) end
end

function FightNotes:Level(level)
	level = tonumber(level)
	if not level or level == self.level then return end
	self.level = level
	self:Note("level", level)
end

function FightNotes:OnLevel(level, ...)
	self:Shape("PlayerLevelChange", level, ...)
	local ok, me = pcall(GameLib.GetPlayerUnit)
	self:Level(tonumber(level) or (ok and call(me, "GetLevel")))
end

function FightNotes:OnUnitLevel(unit, level, ...)
	if not call(unit, "IsThePlayer") then return end
	self:Shape("UnitLevelChanged", unit, level, ...)
	self:Level(tonumber(level) or call(unit, "GetLevel"))
end

function FightNotes:OnPathLevel(level, ...)
	self:Shape("PathLevelUp", level, ...)
	self:Note("path-level", level)
end

-- Once each: the game can say the same thing more than once.
function FightNotes:Once(kind, text)
	local key = kind .. ";" .. text
	if self.done[key] then return end
	self.done[key] = true
	self:Note(kind, text)
end

function FightNotes:OnQuest(quest, state, ...)
	self:Shape("QuestStateChanged", quest, state, ...)
	local ok, completed = pcall(function() return Quest.QuestState_Completed end)
	if ok and completed ~= nil and state == completed then
		self:Once("quest", clean(call(quest, "GetTitle")))
	end
end

function FightNotes:OnAchievement(achievement, ...)
	self:Shape("Achievement", achievement, ...)
	if call(achievement, "IsComplete") then
		self:Once("achievement", clean(call(achievement, "GetName")))
	end
end

-- The game's own message: "Flitterfly Chaser Complete!"
function FightNotes:OnChallenge(id, message, ...)
	self:Shape("ChallengeCompleted", id, message, ...)
	local name = type(message) == "string" and message:gsub("%s*[Cc]omplete!?%s*$", "") or ""
	self:Note("challenge", name ~= "" and name or "completed")
end

function FightNotes:OnTitle(...)
	self:Shape("PlayerTitleChange", ...)
	local ok, me = pcall(GameLib.GetPlayerUnit)
	self:Once("title", clean(ok and call(me, "GetTitle")))
end

function FightNotes:OnUnitEnteredCombat(unit, inCombat)
	self:Shape("UnitEnteredCombat", unit, inCombat)
	if call(unit, "IsThePlayer") then
		if inCombat and not self.fight then
			self.fights = self.fights + 1
			self.fight = { hits = 0, damage = 0 }
			self:Note("start", "fight " .. self.fights)
		elseif not inCombat and self.fight then
			self:Note("end", string.format("fight %d hits %d damage %d",
				self.fights, self.fight.hits, self.fight.damage))
			self.fight = nil
		end
		return
	end
	local id = call(unit, "GetId")
	if id == nil then return end
	if not inCombat then
		if self.foes[id] then
			self:Note("foe-end", self.foes[id] .. (call(unit, "IsDead") and " dead" or " alive"))
		end
		self.foes[id] = nil
	elseif not self.foes[id] and call(unit, "GetType") ~= "Player" then   -- other players nearby fight too
		self.foes[id] = string.format("%s id %s", clean(call(unit, "GetName")), tostring(id))
		self:Note("foe", string.format("%s type %s rank %s level %s health %s", self.foes[id],
			clean(call(unit, "GetType")), clean(call(unit, "GetRank")),
			clean(call(unit, "GetLevel")), clean(call(unit, "GetMaxHealth"))))
	end
end

function FightNotes:OnDamage(args)
	self:Shape("CombatLogDamage", args)
	if type(args) ~= "table" then return end
	if self.fight then
		self.fight.hits = self.fight.hits + 1
		self.fight.damage = self.fight.damage + (tonumber(args.nDamageAmount) or 0)
	end
	if args.bTargetKilled then
		self:Note("kill", named(args.unitTarget) .. " by " .. named(args.unitCaster))
	end
end

function FightNotes:OnDeath(args)
	self:Shape("CombatLogDeath", args)
	local unit = type(args) == "table" and (args.unitCaster or args.unitTarget) or nil
	self:Note("death", named(unit) .. (call(unit, "IsThePlayer") and " (me)" or ""))
end

function FightNotes:OnChangeWorld(...)
	self:Shape("ChangeWorld", ...)
	-- A fight never carries over a loading screen.
	if self.fight then self:Note("end", "fight " .. self.fights .. " left the world") end
	self.fight, self.foes = nil, {}
	self:Note("world", "changed")
end

function FightNotes:OnSubZone(id, name)
	self:Shape("SubZoneChanged", id, name)
	self:Note("zone", clean(id) .. " " .. clean(name))
end

function FightNotes:OnMatchEntered(...) self:Shape("MatchEntered", ...) self:Note("match", "entered") end
function FightNotes:OnMatchExited(...) self:Shape("MatchExited", ...) self:Note("match", "exited") end
function FightNotes:OnMatchFinished(...) self:Shape("MatchFinished", ...) self:Note("match", "finished") end

function FightNotes:OnPublicEventStart(event, ...)
	self:Shape("PublicEventStart", event, ...)
	self:Note("event-start", call(event, "GetName"))
end

function FightNotes:OnPublicEventEnd(event, reason, ...)
	self:Shape("PublicEventEnd", event, reason, ...)
	self:Note("event-end", clean(call(event, "GetName")) .. " reason " .. clean(reason))
end

function FightNotes:OnSlash(_, args)
	if (args or ""):lower():match("^%s*mark") then
		self:Note("mark", "by hand")
		say("marked.")
	else
		say(string.format("%d fights this session, %d notes. They save at logout or /reloadui.",
			self.fights, #self.lines))
	end
end

function FightNotes:OnSave(level)
	if level ~= GameLib.CodeEnumAddonSaveLevel.Account then return nil end
	-- Again at each save: the oldest lines go once there are MAX_LINES.
	if self.about then self:Note("who", self.about .. clean(self.level)) end
	self:Note("save", self.level or "?")   -- when this stretch of play ended
	return { version = 1, saved = os.time(), lines = self.lines }
end

function FightNotes:OnRestore(level, data)
	if level ~= GameLib.CodeEnumAddonSaveLevel.Account or type(data) ~= "table"
		or type(data.lines) ~= "table" then return end
	local all = {}
	for _, line in ipairs(data.lines) do all[#all + 1] = line end
	for _, line in ipairs(self.lines) do all[#all + 1] = line end
	while #all > MAX_LINES do table.remove(all, 1) end
	self.lines = all
end

FightNotes:new():Init()
