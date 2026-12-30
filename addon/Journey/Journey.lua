-- Journey, an add-on for WildStar: writes down fights, deaths, places, dungeon events and milestones
-- (levels, quests, achievements) with the real clock time. The game saves them at logout or /reloadui.
-- Lines are "time;kind;text", and other programs read them: keep that the same.
-- Copyright (C) 2026 Visner-org. GPL-3.0-or-later, see LICENSE.
--
-- /journey share chooses what about your character goes on your page: nothing, until you tick it.
-- /journey shows the counts, /journey copy opens a window that copies the notes, /journey mark adds a note by hand, /journey past reads
-- what the game remembers from before.

require "Apollo"
require "GameLib"
pcall(require, "Quest")
pcall(require, "ApolloTimer")
pcall(require, "QuestLib")
pcall(require, "AchievementsLib")
pcall(require, "CharacterTitle")
pcall(require, "DatacubeLib")
pcall(require, "AbilityBook")
pcall(require, "ActionSetLib")
pcall(require, "Item")

local Journey = {}
Journey.__index = Journey

local VERSION = "0.6.0"   -- toc.xml's
local MAX_LINES = 6000

local function call(obj, method, arg)
	if obj == nil then return nil end
	local ok, value = pcall(function() return obj[method](obj, arg) end)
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

-- The notes as text to paste on a page. Working notes stay out, and so do names of other players that
-- versions before 0.2.3 wrote down.
local function to_text(lines)
	local mine, creatures, out = {}, {}, { "Journey 1" }
	for _, line in ipairs(lines) do
		local kind, text = line:match("^%d+;([%w-]+);(.*)$")
		if kind == "who" then
			mine[text:match("^(.-) |") or ""] = true
		elseif kind == "foe" and not text:find(" type Player ", 1, true) then
			creatures[text:match("^(.-) id %d+ ") or ""] = true
		end
	end
	for _, line in ipairs(lines) do
		local kind, text = line:match("^%d+;([%w-]+);(.*)$")
		local keep = kind and kind ~= "shape" and kind ~= "foe-end"
		if kind == "foe" then
			keep = not text:find(" type Player ", 1, true)
		elseif kind == "death" then
			keep = text:find("%(me%)$")
		elseif kind == "kill" then
			local victim, by = text:match("^(.*) by (.-)$")
			keep = victim and creatures[victim]
			if keep and not mine[by] then line = line:sub(1, #line - #by) .. "?" end
		end
		if keep then out[#out + 1] = line end
	end
	return table.concat(out, "\n") .. "\n", #out - 1
end

-- The copy window, made here so the add-on stays two files. The game only lets its own kind of button
-- (ActionConfirmButton) put text on the clipboard.
local function place(node, l, t, r, b, left, top, right, bottom)
	node.LAnchorPoint, node.TAnchorPoint, node.RAnchorPoint, node.BAnchorPoint = l, t, r, b
	node.LAnchorOffset, node.TAnchorOffset, node.RAnchorOffset, node.BAnchorOffset = left, top, right, bottom
	return node
end
local function button(node)
	node.__XmlNode, node.ButtonType, node.Base, node.Font = "Control", "PushButton", "BK3:btnHolo_Blue_Med", "CRB_Button"
	node.DT_CENTER, node.DT_VCENTER, node.BGColor, node.TextColor = 1, 1, "white", "white"
	-- Placed like the buttons in the game's own error window: any lower, and only their upper half takes clicks.
	node.RelativeToClient, node.NoClip = 0, 1
	node.NormalTextColor, node.PressedTextColor = "UI_BtnTextHoloNormal", "UI_BtnTextHoloPressed"
	node.FlybyTextColor, node.PressedFlybyTextColor = "UI_BtnTextHoloFlyby", "UI_BtnTextHoloPressedFlyby"
	return node
end
local function copy_form()
	return { __XmlNode = "Forms",
		place({ __XmlNode = "Form", Name = "JourneyCopy", Class = "Window", Template = "Holo_Medium", UseTemplateBG = 1,
			Border = 1, Picture = 0, Moveable = 1, Escapable = 1, Overlapped = 1, SwallowMouseClicks = 1, BGColor = "white", TextColor = "white",
			place({ __XmlNode = "Control", Name = "Words", Class = "Window", Font = "CRB_InterfaceMedium", TextColor = "UI_TextHoloBody",
				BGColor = "white", RelativeToClient = 1, IgnoreMouse = 1, DT_WORDBREAK = 1, DT_CENTER = 1, Text = "" }, 0, 0, 1, 1, 20, 24, -20, -90),
			place(button({ Name = "Copy", Class = "ActionConfirmButton", Text = "Copy my notes" }), 0.5, 1, 0.5, 1, -200, -110, 0, -37),
			place(button({ Name = "Close", Class = "Button", Text = "Close",
				{ __XmlNode = "Event", Name = "ButtonSignal", Function = "OnCloseCopy" } }), 0.5, 1, 0.5, 1, 10, -110, 200, -37),
		}, 0.5, 0.5, 0.5, 0.5, -270, -140, 270, 140) }
end

local function say(text)
	text = "Journey: " .. text
	local ok = pcall(function()
		ChatSystemLib.PostOnChannel(ChatSystemLib.ChatChannel_Command, text, "")
	end)
	if not ok then pcall(Print, text) end
end

function Journey:new()
	return setmetatable({ share = {}, me = {}, lines = {}, read = {}, shapes = {}, foes = {}, done = {}, fights = 0, fight = nil }, self)
end

function Journey:Init()
	Apollo.RegisterAddon(self, false, "", {})
end

function Journey:Note(kind, text)
	self.lines[#self.lines + 1] = os.time() .. ";" .. kind .. ";" .. clean(text)
	if #self.lines > MAX_LINES then table.remove(self.lines, 1) end
end

-- What an event hands over, noted once for each event: shows what this server really sends.
function Journey:Shape(event, ...)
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

function Journey:OnLoad()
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
		InterfaceMenuListHasLoaded = "OnMenu",
		JourneyShare = "OpenShare",
	}) do
		Apollo.RegisterEventHandler(event, handler, self)
	end
	Apollo.RegisterSlashCommand("journey", "OnSlash", self)
	Apollo.RegisterSlashCommand("fn", "OnSlash", self)   -- the old name
	self:OnMenu()
	self:Note("load", VERSION)
	-- After /reloadui the character is there already, or a moment later.
	pcall(function() self.timer = ApolloTimer.Create(1, true, "OnCharacter", self) end)
	self:OnCharacter()
	-- The chat isn't ready to show anything yet.
	pcall(function() self.hello = ApolloTimer.Create(5, false, "OnHello", self) end)
	pcall(function() self.ask = ApolloTimer.Create(8, false, "OnAsk", self) end)
	-- Kept fresh while playing: at logout the game may not answer anymore.
	pcall(function() self.keep = ApolloTimer.Create(60, true, "Snapshot", self) end)
end

-- A line in the game's menu at the bottom left, which can be pinned to the bar. Said on loading too, as the
-- menu may be there before us.
function Journey:OnMenu()
	pcall(function()
		Event_FireGenericEvent("InterfaceMenuList_NewAddOn", "Journey",
			{ "JourneyShare", "", "Icon_Windows32_UI_CRB_InterfaceMenu_WelcomeWindow" })
	end)
end

function Journey:OnHello()
	say("on. Type /journey to check it.")
	if not self.told then   -- once
		self.told = true
		say('new button! Open the game menu (bottom left) and pin "Journey" to your bar.')
	end
end

-- Whose notes these are: the lines after it, up to the next one, are this character's.
function Journey:OnCharacter()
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
	self:Highest()
	self:Note("who", self.about .. clean(self.level))
	if self.timer then pcall(function() self.timer:Stop() end) end
	-- A moment later: quests and achievements arrive after the character.
	pcall(function() self.later = ApolloTimer.Create(10, false, "OnPast", self) end)
end

-- What the game still remembers from before the add-on was there: read once for each character, and again with
-- /journey past. One "past" note each: kind|date or story|name. The game keeps no old kills or knockouts.
local PAST_MAX = 1000

local function part(value) return (clean(value):gsub("|", " ")) end

-- The game writes these times in UTC, in its own language: "12/28/2026 4:45:26 AM", "28.12.2026 16:45:26".
-- Only the day is kept, as it was where the player is.
local function days(dates)
	local dayFirst = false
	for _, date in ipairs(dates) do
		if (tonumber(date:match("^(%d%d?)/")) or 0) > 12 then dayFirst = true end
	end
	return function(date)
		local a, b, year, rest = date:match("^(%d%d?)/(%d%d?)/(%d%d%d%d)(.*)")
		if a and dayFirst then a, b = b, a end
		if not a then b, a, year, rest = date:match("^(%d%d?)%.(%d%d?)%.(%d%d%d%d)(.*)") end
		if not a then return "" end
		local plain = string.format("%04d-%02d-%02d", year, a, b)
		local hour, minute = rest:match("(%d%d?):(%d%d)")
		if not hour then return plain end
		hour = tonumber(hour)
		if rest:find("[AP]M") then hour = hour % 12 + (rest:find("PM") and 12 or 0) end
		local ok, mine = pcall(function()
			-- As if it were a time here, then moved by how far here is from UTC
			local t = os.time({ year = tonumber(year), month = tonumber(a), day = tonumber(b), hour = hour, min = tonumber(minute) })
			local utc = os.date("!*t", t)
			utc.isdst = os.date("*t", t).isdst
			return os.date("%Y-%m-%d", t + os.difftime(t, os.time(utc)))
		end)
		return ok and mine or plain
	end
end

function Journey:PastAchievements(add)
	local done, dates = {}, {}
	for _, a in pairs(AchievementsLib.GetAchievements()) do
		if call(a, "IsComplete") then
			local date = tostring(call(a, "GetDateCompleted") or "")
			done[#done + 1] = { name = call(a, "GetName"), date = date }
			dates[#dates + 1] = date
		end
	end
	local day = days(dates)
	for _, a in ipairs(done) do add("achievement", day(a.date), a.name) end
end

function Journey:PastTitles(add)
	for _, title in pairs(CharacterTitle.GetAvailableTitles()) do
		add("title", "", call(title, "GetTitle") or call(title, "GetName"))
	end
end

function Journey:PastLore(add)
	local zones = {}
	for _, fn in ipairs({ "GetZonesWithDatacubes", "GetZonesWithJournals", "GetZonesWithTales" }) do
		for _, zone in pairs(DatacubeLib[fn]() or {}) do zones[zone.nZoneId] = true end
	end
	for id in pairs(zones) do
		for _, fn in ipairs({ "GetDatacubesForZone", "GetJournalsForZone", "GetTalesForZone" }) do
			for _, entry in pairs(DatacubeLib[fn](id) or {}) do
				if entry.bIsComplete then add("lore", "", entry.strTitle) end
			end
		end
	end
end

function Journey:PastQuests(add)
	local categories = QuestLib.GetKnownCategories() or {}
	for _, episode in pairs(QuestLib.GetAllEpisodes(true, true)) do
		local lists = { call(episode, "GetAllQuests") }
		for _, category in pairs(categories) do
			lists[#lists + 1] = call(episode, "GetAllQuests", call(category, "GetId"))
		end
		for _, list in pairs(lists) do
			for _, quest in pairs(list) do
				if call(quest, "GetState") == Quest.QuestState_Completed then
					add("quest", call(episode, "GetTitle"), call(quest, "GetTitle"))
				end
			end
		end
	end
end

-- Returns how many were noted, or nil if the game didn't answer.
function Journey:Past()
	local count, had = 0, {}
	local function add(kind, extra, name)
		if not name or name == "" or count >= PAST_MAX then return end
		local text = kind .. "|" .. part(extra or "") .. "|" .. part(name)
		if had[text] then return end
		had[text] = true
		count = count + 1
		self:Note("past", text)
	end
	-- Each on its own: one the server doesn't have mustn't stop the rest. Quests last: they're the longest.
	local answered = pcall(self.PastAchievements, self, add)
	pcall(self.PastTitles, self, add)
	pcall(self.PastLore, self, add)
	pcall(self.PastQuests, self, add)
	return (answered or count > 0) and count or nil
end

function Journey:OnPast()
	if not self.who or self.read[self.who] then return end
	if self:Past() then self.read[self.who] = true end
end

-- A dungeon can scale a character down, and the game then gives the lower number. Levels never really go down,
-- so the highest one seen for this character is the real one.
function Journey:Highest()
	if not self.about then return end
	self.top = self.top or {}
	local level = math.max(tonumber(self.level) or 0, self.top[self.about] or 0)
	if level > 0 then self.level, self.top[self.about] = level, level end
end

function Journey:Level(level)
	level = tonumber(level)
	if not level or level <= (tonumber(self.level) or 0) then return end
	self.level = level
	self:Highest()
	self:Note("level", level)
end

function Journey:OnLevel(level, ...)
	self:Shape("PlayerLevelChange", level, ...)
	local ok, me = pcall(GameLib.GetPlayerUnit)
	self:Level(tonumber(level) or (ok and call(me, "GetLevel")))
end

function Journey:OnUnitLevel(unit, level, ...)
	if not call(unit, "IsThePlayer") then return end
	self:Shape("UnitLevelChanged", unit, level, ...)
	self:Level(tonumber(level) or call(unit, "GetLevel"))
end

function Journey:OnPathLevel(level, ...)
	self:Shape("PathLevelUp", level, ...)
	self:Note("path-level", level)
end

-- Once each: the game can say the same thing more than once.
function Journey:Once(kind, text)
	local key = kind .. ";" .. text
	if self.done[key] then return end
	self.done[key] = true
	self:Note(kind, text)
end

function Journey:OnQuest(quest, state, ...)
	self:Shape("QuestStateChanged", quest, state, ...)
	local ok, completed = pcall(function() return Quest.QuestState_Completed end)
	if ok and completed ~= nil and state == completed then
		self:Once("quest", clean(call(quest, "GetTitle")))
	end
end

function Journey:OnAchievement(achievement, ...)
	self:Shape("Achievement", achievement, ...)
	if call(achievement, "IsComplete") then
		self:Once("achievement", clean(call(achievement, "GetName")))
	end
end

-- The game's own message: "Flitterfly Chaser Complete!"
function Journey:OnChallenge(id, message, ...)
	self:Shape("ChallengeCompleted", id, message, ...)
	local name = type(message) == "string" and message:gsub("%s*[Cc]omplete!?%s*$", "") or ""
	self:Note("challenge", name ~= "" and name or "completed")
end

function Journey:OnTitle(...)
	self:Shape("PlayerTitleChange", ...)
	local ok, me = pcall(GameLib.GetPlayerUnit)
	self:Once("title", clean(ok and call(me, "GetTitle")))
end

function Journey:OnUnitEnteredCombat(unit, inCombat)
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

function Journey:OnDamage(args)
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

function Journey:OnDeath(args)
	self:Shape("CombatLogDeath", args)
	local unit = type(args) == "table" and (args.unitCaster or args.unitTarget) or nil
	self:Note("death", named(unit) .. (call(unit, "IsThePlayer") and " (me)" or ""))
end

function Journey:OnChangeWorld(...)
	self:Shape("ChangeWorld", ...)
	-- A fight never carries over a loading screen.
	if self.fight then self:Note("end", "fight " .. self.fights .. " left the world") end
	self.fight, self.foes = nil, {}
	self:Note("world", "changed")
end

function Journey:OnSubZone(id, name)
	self:Shape("SubZoneChanged", id, name)
	self:Note("zone", clean(id) .. " " .. clean(name))
end

function Journey:OnMatchEntered(...) self:Shape("MatchEntered", ...) self:Note("match", "entered") end
function Journey:OnMatchExited(...) self:Shape("MatchExited", ...) self:Note("match", "exited") end
function Journey:OnMatchFinished(...) self:Shape("MatchFinished", ...) self:Note("match", "finished") end

function Journey:OnPublicEventStart(event, ...)
	self:Shape("PublicEventStart", event, ...)
	self:Note("event-start", call(event, "GetName"))
end

function Journey:OnPublicEventEnd(event, reason, ...)
	self:Shape("PublicEventEnd", event, reason, ...)
	self:Note("event-end", clean(call(event, "GetName")) .. " reason " .. clean(reason))
end

function Journey:OnSlash(_, args)
	if (args or ""):lower():match("^%s*mark") then
		self:Note("mark", "by hand")
		say("marked.")
	elseif (args or ""):lower():match("^%s*past") then
		local count = self:Past()
		say(count and (count .. " things from before noted.") or "the game didn't say what came before.")
	elseif (args or ""):lower():match("^%s*share") then
		self:OpenShare()
	elseif (args or ""):lower():match("^%s*copy") then
		self:OpenCopy()
	else
		say(string.format("version " .. VERSION .. ". %d fights this session, %d notes. They save at logout or /reloadui. /journey copy copies them. /journey share: your gear and build.",
			self.fights, #self.lines))
	end
end

function Journey:OpenCopy()
	self:OnCloseCopy()
	-- Your gear and build are kept apart from the notes: they go in the copy too.
	pcall(self.Snapshot, self)
	local all = {}
	for _, line in ipairs(self.lines) do all[#all + 1] = line end
	for _, lines in pairs(self.me) do
		for _, line in ipairs(lines) do all[#all + 1] = line end
	end
	local text, count = to_text(all)
	local ok = pcall(function()
		self.copyWindow = Apollo.LoadForm(XmlDoc.CreateFromTable(copy_form()), "JourneyCopy", nil, self)
		self.copyWindow:FindChild("Words"):SetText(string.format(
			"%d notes. Press the button, then paste them on your Journey page.", count))
		self.copyWindow:FindChild("Copy"):SetActionData(GameLib.CodeEnumConfirmButtonType.CopyToClipboard, text)
		self.copyWindow:Show(true)
	end)
	if not ok then
		self:OnCloseCopy()
		say("couldn't open the copy window. Your notes still save at logout or /reloadui.")
	end
end

function Journey:OnCloseCopy()
	local window = self.copyWindow
	self.copyWindow = nil
	if window then pcall(function() window:Destroy() end) end
end

-- Your character, for your journey page: gear, abilities and AMPs. Only what's ticked is written down, and only
-- the newest of each character, apart from the notes. Lines are "time;kind;text" like the notes.
local CHOICES = {
	{ "gear", "g", "My gear, on my journey page" },
	{ "build", "b", "My abilities and AMPs, on my journey page" },
	{ "list", "l", "My build in the anonymous class list (no name)" },
}
local SLOTS = {
	{ "WeaponPrimary", "Weapon" }, { "Shields", "Shield" }, { "Head", "Head" }, { "Shoulder", "Shoulders" },
	{ "Chest", "Chest" }, { "Hands", "Hands" }, { "Legs", "Legs" }, { "Feet", "Feet" },
	{ "WeaponAttachment", "Weapon attachment" }, { "System", "Support system" }, { "Gadget", "Gadget" },
	{ "Augment", "Augment" }, { "Implant", "Implant" },
}

-- Each of these gives a list of "text" lines, empty if the game doesn't say.
local function gear_lines(me)
	local out, names = {}, {}
	for order, slot in ipairs(SLOTS) do
		local number = GameLib.CodeEnumEquippedItems[slot[1]]
		if number then names[number] = { order, slot[2] } end
	end
	for _, item in ipairs(call(me, "GetEquippedItems") or {}) do
		local slot, name = names[call(item, "GetSlot") or -1], call(item, "GetName")
		if slot and name then
			out[#out + 1] = { slot[1], slot[2] .. "|" .. tostring(call(item, "GetItemQuality") or "") .. "|" .. name }
		end
	end
	table.sort(out, function(a, b) return a[1] < b[1] end)
	for i, row in ipairs(out) do out[i] = row[2] end
	return out
end

-- The abilities on the action bar, with their tier.
local function skill_lines()
	local known, out = {}, {}
	for _, ability in pairs(AbilityBook.GetAbilitiesList() or {}) do known[ability.nId] = ability end
	for _, id in ipairs(ActionSetLib.GetCurrentActionSet() or {}) do
		local ability = known[id]
		if ability then out[#out + 1] = tostring(ability.nCurrentTier or 1) .. "|" .. tostring(ability.strName) end
	end
	return out
end

local function amp_lines()
	local out = {}
	local data = AbilityBook.GetEldanAugmentationData(AbilityBook.GetCurrentSpec())
	for _, amp in ipairs(data and data.tAugments or {}) do
		if amp.eEldanAvailability == AbilityBook.CodeEnumEldanAvailability.Activated then
			out[#out + 1] = tostring(amp.strTitle)
		end
	end
	return out
end

-- Keeps what the game says now. What it won't say now (while logging out, say) stays as it was.
function Journey:Snapshot()
	if not self.asked then return end
	local me = GameLib.GetPlayerUnit()
	local name = call(me, "GetName")
	if not name or name == "" then return end
	local had = self.me[name] or {}
	local now, flags = os.time(), ""
	for _, choice in ipairs(CHOICES) do
		if self.share[choice[1]] then flags = flags .. choice[2] end
	end
	local out = { string.format("%d;me;%s|%s|%s|%s", now, clean(name),
		clean(enum("CodeEnumClass", call(me, "GetClassId"))), clean(self.level or call(me, "GetLevel")), flags) }
	local function part(kind, wanted, read)
		if not wanted then return end
		local ok, found = pcall(read, me)
		if not ok or #found == 0 then
			found = {}
			for _, line in ipairs(had) do
				local text = line:match("^%d+;" .. kind:gsub("-", "%%-") .. ";(.*)$")
				if text then found[#found + 1] = text end
			end
		end
		for _, text in ipairs(found) do out[#out + 1] = now .. ";" .. kind .. ";" .. clean(text) end
	end
	part("me-gear", self.share.gear, gear_lines)
	part("me-skill", self.share.build or self.share.list, skill_lines)
	part("me-amp", self.share.build or self.share.list, amp_lines)
	self.me[name] = out
end

local function share_form()
	local form = { __XmlNode = "Form", Name = "JourneyShare", Class = "Window", Template = "Holo_Medium", UseTemplateBG = 1,
		Border = 1, Picture = 0, Moveable = 1, Escapable = 1, Overlapped = 1, SwallowMouseClicks = 1, BGColor = "white", TextColor = "white",
		place({ __XmlNode = "Control", Name = "Words", Class = "Window", Font = "CRB_InterfaceMedium", TextColor = "UI_TextHoloBody",
			BGColor = "white", RelativeToClient = 1, IgnoreMouse = 1, DT_WORDBREAK = 1, DT_CENTER = 1,
			Text = "Journey can also show your character on your journey page. Nothing about it is collected unless you tick it. Change it any time with /journey share." },
			0, 0, 1, 0, 20, 24, -20, 120),
		place(button({ Name = "Save", Class = "Button", Text = "Save",
			{ __XmlNode = "Event", Name = "ButtonSignal", Function = "OnSaveShare" } }), 0.5, 1, 0.5, 1, -95, -110, 95, -37),
	}
	for i, choice in ipairs(CHOICES) do
		local top = 110 + (i - 1) * 40
		form[#form + 1] = place({ __XmlNode = "Control", Name = choice[1], Class = "Button", ButtonType = "Check", Base = "BK3:btnHolo_Check",
			DrawAsCheckbox = 1, Font = "CRB_InterfaceMedium", Text = choice[3], DT_VCENTER = 1, BGColor = "white", TextColor = "white",
			NormalTextColor = "white", PressedTextColor = "white", FlybyTextColor = "white", PressedFlybyTextColor = "white",
			RelativeToClient = 1 }, 0, 0, 1, 0, 30, top, -20, top + 36)
	end
	return { __XmlNode = "Forms", place(form, 0.5, 0.5, 0.5, 0.5, -250, -220, 250, 220) }
end

function Journey:OpenShare()
	self:OnCloseShare()
	local ok = pcall(function()
		self.shareWindow = Apollo.LoadForm(XmlDoc.CreateFromTable(share_form()), "JourneyShare", nil, self)
		for _, choice in ipairs(CHOICES) do
			self.shareWindow:FindChild(choice[1]):SetCheck(self.share[choice[1]] == true)
		end
		self.shareWindow:Show(true)
	end)
	if not ok then
		self:OnCloseShare()
		say("couldn't open the sharing window.")
	end
	return ok
end

function Journey:OnCloseShare()
	local window = self.shareWindow
	self.shareWindow = nil
	if window then pcall(function() window:Destroy() end) end
end

function Journey:OnSaveShare()
	if not self.shareWindow then return end
	local any = false
	for _, choice in ipairs(CHOICES) do
		self.share[choice[1]] = self.shareWindow:FindChild(choice[1]):IsChecked() and true or false
		any = any or self.share[choice[1]]
	end
	self.asked = true
	self:OnCloseShare()
	pcall(self.Snapshot, self)
	say(any and "saved. It's sent with your notes, after logout or /reloadui." or "saved. Nothing about your character is shared.")
end

-- Asks once, after an update or a first install.
function Journey:OnAsk()
	if not self.asked and self:OpenShare() then self.asked = true end
end

function Journey:OnSave(level)
	if level ~= GameLib.CodeEnumAddonSaveLevel.Account then return nil end
	-- Again at each save: the oldest lines go once there are MAX_LINES.
	if self.about then self:Note("who", self.about .. clean(self.level)) end
	self:Note("save", self.level or "?")   -- when this stretch of play ended
	pcall(self.Snapshot, self)
	return { version = 1, saved = os.time(), lines = self.lines, read = self.read,
		share = self.share, asked = self.asked, told = self.told, me = self.me, top = self.top }
end

function Journey:OnRestore(level, data)
	if level ~= GameLib.CodeEnumAddonSaveLevel.Account or type(data) ~= "table"
		or type(data.lines) ~= "table" then return end
	for name in pairs(type(data.read) == "table" and data.read or {}) do self.read[name] = true end
	for key, value in pairs(type(data.share) == "table" and data.share or {}) do self.share[key] = value == true end
	for name, lines in pairs(type(data.me) == "table" and data.me or {}) do self.me[name] = lines end
	self.asked = self.asked or data.asked == true
	self.told = self.told or data.told == true
	self.top = self.top or {}
	for about, level in pairs(type(data.top) == "table" and data.top or {}) do
		self.top[about] = math.max(tonumber(level) or 0, self.top[about] or 0)
	end
	self:Highest()
	local all = {}
	for _, line in ipairs(data.lines) do all[#all + 1] = line end
	for _, line in ipairs(self.lines) do all[#all + 1] = line end
	while #all > MAX_LINES do table.remove(all, 1) end
	self.lines = all
end

Journey:new():Init()
