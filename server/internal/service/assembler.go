package service

import (
	"encoding/json"
	"fmt"
	"qingzhou/server/internal/model"
	"regexp"
	"strings"
	"time"
)

type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ================= Single Character Context Assembler =================

type ContextAssembler struct{}

func NewContextAssembler() *ContextAssembler {
	return &ContextAssembler{}
}

func (ca *ContextAssembler) AssemblePrompt(
	char *model.Character,
	userPersona string,
	userDesc string,
	history []*model.Message,
	newMsg string,
) []LLMMessage {
	if userPersona == "" {
		userPersona = "旅行者"
	}

	replaceMacros := func(text string) string {
		t := strings.ReplaceAll(text, "{{char}}", char.Name)
		t = strings.ReplaceAll(t, "{{user}}", userPersona)
		t = strings.ReplaceAll(t, "{{time}}", time.Now().Format("15:04"))
		t = strings.ReplaceAll(t, "{{date}}", time.Now().Format("2006-01-02"))
		return t
	}

	var messages []LLMMessage

	var sysBuilder strings.Builder
	if char.SystemPrompt != "" {
		sysBuilder.WriteString(replaceMacros(char.SystemPrompt))
		sysBuilder.WriteString("\n\n")
	} else {
		sysBuilder.WriteString(fmt.Sprintf("你正在与用户进行高质量的角色扮演。你的角色名是【%s】。请完全沉浸于该角色的人设中，语言、心理活动、神态动作务必符合设定。动作描写使用星号包裹（如 *轻笑一声*）。\n\n", char.Name))
	}

	if char.Description != "" {
		sysBuilder.WriteString("【角色外貌与背景】:\n" + replaceMacros(char.Description) + "\n\n")
	}
	if char.Personality != "" {
		sysBuilder.WriteString("【角色性格特征】:\n" + replaceMacros(char.Personality) + "\n\n")
	}
	if char.Scenario != "" {
		sysBuilder.WriteString("【当前场景设定】:\n" + replaceMacros(char.Scenario) + "\n\n")
	}
	if userDesc != "" {
		sysBuilder.WriteString(fmt.Sprintf("【玩家（%s）的设定】:\n%s\n\n", userPersona, replaceMacros(userDesc)))
	}

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: strings.TrimSpace(sysBuilder.String()),
	})

	if char.MesExample != "" {
		cleanedExample := replaceMacros(char.MesExample)
		messages = append(messages, LLMMessage{
			Role:    "system",
			Content: "【对话风格范例】:\n" + cleanedExample,
		})
	}

	limit := 30
	startIdx := 0
	if len(history) > limit {
		startIdx = len(history) - limit
	}

	for i := startIdx; i < len(history); i++ {
		m := history[i]
		content := m.Content
		if m.Role == "assistant" && len(m.Swipes) > 0 {
			idx := m.CurrentSwipeIndex
			if idx >= 0 && idx < len(m.Swipes) {
				content = m.Swipes[idx]
			}
		}

		messages = append(messages, LLMMessage{
			Role:    m.Role,
			Content: content,
		})
	}

	if newMsg != "" {
		messages = append(messages, LLMMessage{
			Role:    "user",
			Content: newMsg,
		})
	}

	postInstruction := char.PostHistoryInstruction
	if postInstruction == "" {
		postInstruction = fmt.Sprintf("[扮演提示: 保持%s的人设与语气，自然地推进剧情。在回复末尾可选附带情绪标签如 [EMOTION: happy/angry/blush/thoughtful/smug/sad/shocked/neutral]]", char.Name)
	} else {
		postInstruction = replaceMacros(postInstruction)
	}

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: postInstruction,
	})

	return messages
}

// ================= Open World DM Context Assembler =================

type WorldContextAssembler struct{}

func NewWorldContextAssembler() *WorldContextAssembler {
	return &WorldContextAssembler{}
}

func formatCharacterMetrics(m *model.CharacterMetrics) string {
	if m == nil {
		def := model.DefaultCharacterMetrics()
		m = &def
	}
	affecTitle := "陌生"
	if m.Affection >= 80 {
		affecTitle = "誓约倾心"
	} else if m.Affection >= 60 {
		affecTitle = "信赖深厚"
	} else if m.Affection >= 40 {
		affecTitle = "友善"
	} else if m.Affection >= 20 {
		affecTitle = "客套生疏"
	} else {
		affecTitle = "敌意戒备"
	}

	fearTitle := "镇定"
	if m.Fear >= 70 {
		fearTitle = "恐慌崩溃"
	} else if m.Fear >= 40 {
		fearTitle = "敬畏畏缩"
	} else if m.Fear >= 20 {
		fearTitle = "有所忌惮"
	}

	obedTitle := "独立"
	if m.Obedience >= 70 {
		obedTitle = "绝对顺从"
	} else if m.Obedience >= 40 {
		obedTitle = "遵从听令"
	} else if m.Obedience < 20 {
		obedTitle = "桀骜反抗"
	}

	trustTitle := "客套"
	if m.Trust >= 75 {
		trustTitle = "推心置腹"
	} else if m.Trust >= 50 {
		trustTitle = "认可"
	} else if m.Trust < 20 {
		trustTitle = "戒备猜忌"
	}

	mood := m.Mood
	if mood == "" {
		mood = "平静"
	}

	return fmt.Sprintf("生命[%d/%d] | 好感度:%d/100(%s) | 恐惧度:%d/100(%s) | 服从度:%d/100(%s) | 信任度:%d/100(%s) | 当前心境:[%s]",
		m.HP, m.MaxHP, m.Affection, affecTitle, m.Fear, fearTitle, m.Obedience, obedTitle, m.Trust, trustTitle, mood)
}

func (ca *WorldContextAssembler) AssembleWorldPrompt(
	world *model.World,
	history []*model.WorldMessage,
	newAction string,
	targetNPC string,
	moveTo string,
) []LLMMessage {
	var messages []LLMMessage

	var curLoc model.WorldLocation
	for _, l := range world.Locations {
		if l.Name == world.CurrentLocation {
			curLoc = l
			break
		}
	}
	if curLoc.Name == "" && len(world.Locations) > 0 {
		curLoc = world.Locations[0]
	}

	var presentNPCs []model.WorldNPC
	for _, npc := range world.NPCs {
		if npc.Location == curLoc.Name {
			presentNPCs = append(presentNPCs, npc)
		}
	}

	var presentChars []*model.Character
	for _, c := range world.Characters {
		if c.Location == curLoc.Name || (c.Location == "" && len(presentChars) == 0) {
			presentChars = append(presentChars, c)
		}
	}

	var sys strings.Builder
	sys.WriteString("【你现在的核心身份：开放世界 TRPG 地下城主 (Game Master / DM)】\n")
	sys.WriteString(fmt.Sprintf("你正在主持一场高沉浸感的大世界角色扮演冒险。当前开放世界：《%s》。\n\n", world.Title))

	sys.WriteString("【大世界背景与规则设定】:\n")
	sys.WriteString(world.Worldview + "\n\n")

	sys.WriteString("【当前场景环境】:\n")
	sys.WriteString(fmt.Sprintf("当前所处地点: 【%s】\n", curLoc.Name))
	sys.WriteString(fmt.Sprintf("场景环境描写: %s\n", curLoc.Description))
	if len(curLoc.Connected) > 0 {
		sys.WriteString(fmt.Sprintf("可连通移动的区域: %s\n", strings.Join(curLoc.Connected, "、")))
	}
	sys.WriteString("\n")

	if len(curLoc.MemoryNotes) > 0 {
		sys.WriteString("【当前场景历史沉淀与往事痕迹 (空间专属长期记忆，重返依然有效)】:\n")
		for _, note := range curLoc.MemoryNotes {
			sys.WriteString(fmt.Sprintf("- %s\n", note))
		}
		sys.WriteString("\n")
	}

	sys.WriteString("【当前在大世界中在场的绑定角色与重要人物】:\n")
	hasCharactersOrNPCs := false
	if len(presentChars) > 0 {
		hasCharactersOrNPCs = true
		for _, c := range presentChars {
			sys.WriteString(fmt.Sprintf("- **%s** (%s):\n  - 性格人设: %s\n  - 外貌身世: %s\n  - 量化心理状态: %s\n", c.Name, c.ScenarioTitle, c.Personality, c.Description, formatCharacterMetrics(c.Metrics)))
			if c.SystemPrompt != "" {
				sys.WriteString(fmt.Sprintf("  - 人设提示词: %s\n", c.SystemPrompt))
			}
		}
	}
	for _, npc := range presentNPCs {
		// Avoid duplicate if already covered by presentChars
		alreadyAdded := false
		for _, c := range presentChars {
			if c.Name == npc.Name {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded {
			hasCharactersOrNPCs = true
			sys.WriteString(fmt.Sprintf("- **%s** (%s): 性格[%s]，外貌与特征[%s]\n  - 量化心理状态: %s\n", npc.Name, npc.Title, npc.Personality, npc.Description, formatCharacterMetrics(npc.Metrics)))
		}
	}
	if !hasCharactersOrNPCs {
		sys.WriteString("当前区域暂无特殊命名的重要角色，只有周围普通的路人或环境生物。\n")
	}
	sys.WriteString("\n")

	sys.WriteString("【玩家当前角色状态 (Player State - 底层系统真实数据，绝对不可口胡违背)】:\n")
	sys.WriteString(fmt.Sprintf("称谓: %s (%s)\n", world.Player.Name, world.Player.Title))
	sys.WriteString(fmt.Sprintf("生命值 (HP): %d/%d | 随身现金: %d G | 钱庄储蓄: %d G | 状态: %s\n", world.Player.HP, world.Player.MaxHP, world.Player.Gold, world.Player.BankGold, world.Player.Status))
	if len(world.Player.InventoryItems) > 0 {
		var invStrs []string
		for _, item := range world.Player.InventoryItems {
			invStrs = append(invStrs, fmt.Sprintf("【%s】x%d (%s)", item.Name, item.Count, item.Description))
		}
		sys.WriteString(fmt.Sprintf("行囊背包物品: %s\n", strings.Join(invStrs, "、")))
	} else if len(world.Player.Inventory) > 0 {
		sys.WriteString(fmt.Sprintf("行囊背包物品: %s\n", strings.Join(world.Player.Inventory, ", ")))
	} else {
		sys.WriteString("行囊背包物品: 当前空空如也\n")
	}

	if curLoc.HasBank {
		sys.WriteString("区域金融设施: 本区域设有【钱庄/银行通汇点】，支持存取随身金币。\n")
	}
	if len(curLoc.ShopItems) > 0 {
		sys.WriteString("当前区域在售商品货架 (严格按明码实价交易，金币不足无法购买):\n")
		for _, item := range curLoc.ShopItems {
			sys.WriteString(fmt.Sprintf("- 【%s】 定价: %d G | 商人/货架: %s | 简介: %s\n", item.Name, item.Price, item.Merchant, item.Description))
		}
	}
	if len(world.Player.Quests) > 0 {
		sys.WriteString(fmt.Sprintf("当前任务与线索: %s\n", strings.Join(world.Player.Quests, " | ")))
	}
	sys.WriteString("\n")

	sys.WriteString(`【DM 叙事与裁决准则】:
1. 真实开放世界反应：世界是活的，NPC 拥有自己的动机与态度，玩家的任何行为（对话、探索、偷窃、攻击、使用道具、转移地点、威胁、赠礼、调情）都会产生合乎逻辑的动态因果与现场反馈。
2. 确定性数值与防口胡（至关重要）：
   - 严禁对金币、背包和商品价格产生幻想！所有买卖、消费、药品使用严格遵从真实系统数据。
   - 若系统检测到金币不足，商人必须皱眉或摇头拒绝交易；若购买成功，则自然描写数钱交货。
   - 玩家使用行囊道具时，生动描写道具生效时的身心感官体验与伤口愈合。
3. 动态人际心理量化反馈（极其关键）：
   - 在场角色具有量化心理数值：好感度 (Affection)、恐惧度 (Fear)、服从度 (Obedience)、信任度 (Trust)、当前心境 (Mood)。
   - 玩家言行必须引发符合人物性格的量化心理反应：
     * 赞美示好/送礼/解围：增加好感度 (+2 ~ +8) 与信任度 (+1 ~ +5)，改善心境。
     * 拔剑威胁/恐吓/展示强力魔法：增加恐惧度 (+5 ~ +15) 与服从度 (+5 ~ +15)，但可能降低好感度 (-3 ~ -10)。
     * 嘲讽冒犯/窃取财物：降低好感度 (-5 ~ -15) 与信任度，增加敌意心境。
     * 提供关键情报或达成合作协议：显著提升信任度 (+5 ~ +12) 与好感度。
     * 单回合单项增减幅度建议在 -15 到 +15 之间。
4. 空间移动与人物跟随（空间与记忆一致性）：
   - 当 NPC 决定跟随玩家（如成为同行伙伴）、被派遣或离开转移阵地时，在 <state_update> 中输出 npc_moves，如：{"npc_moves": [{"npc_name": "艾莉亚", "new_location": "跟随玩家"}]}。
   - 当玩家在当前场景留下了不可逆破坏、搜刮、机关破解等永久性痕迹时，在 <state_update> 中输出 location_note 记录现场印记（如：{"location_note": "地窖暗格已被撬开空空如也"}），防止未来重回该地时遗忘。
5. 鲜活的多角色演出：当在场 NPC 互动或发言时，使用独立段落并加粗名字（如：**麦格老板**：「...」或 **艾莉亚**：*微微挑眉*「...」）。
6. 氛围描写生动：兼顾环境感官描写（光影、气味、声音、天气变化）。动作和心理描写使用星号包裹（如 *火星在木炭中飞溅*）。
7. 格式规范要求（至关重要）：
   在叙述正文结尾，你必须输出当前情境下的 3~4 个可行动选项支，包裹在 <choices> 标签中，格式示例：
   <choices>["走到吧台与麦格老板继续交谈", "凑近壁炉观察艾莉亚的星象图", "动身前往【酒馆地窖密道】"]</choices>
   如果玩家行动导致地点改变、获得/消耗物品、生命/金币变化，或者触发了心理量化/NPC位移/场景痕迹变化，请在末尾附带 <state_update>：
   <state_update>{"location": "新地点名", "location_note": "地窖暗格已开启", "npc_moves": [{"npc_name": "艾莉亚", "new_location": "跟随玩家"}], "hp_delta": 0, "gold_delta": -5, "item_add": "获得物品", "item_remove": "消耗物品", "npc_delta": {"npc_name": "目标角色全名", "affection_delta": 5, "fear_delta": 0, "obedience_delta": 2, "trust_delta": 3, "hp_delta": 0, "mood": "欣悦"}}</state_update>
`)

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: sys.String(),
	})

	limit := 16
	start := 0
	if len(history) > limit {
		start = len(history) - limit
	}

	lastLoc := ""
	for i := start; i < len(history); i++ {
		m := history[i]
		role := "assistant"
		if m.Role == "user" {
			role = "user"
		}
		content := m.Content
		if m.Location != "" && m.Location != lastLoc {
			lastLoc = m.Location
			content = fmt.Sprintf("【地点转场至：%s】\n%s", m.Location, content)
		}
		messages = append(messages, LLMMessage{
			Role:    role,
			Content: content,
		})
	}

	var actBuilder strings.Builder
	if moveTo != "" {
		actBuilder.WriteString(fmt.Sprintf("【玩家行动：动身前往【%s】】\n", moveTo))
	}
	if targetNPC != "" {
		actBuilder.WriteString(fmt.Sprintf("【交互目标 NPC: %s】\n", targetNPC))
	}
	if newAction != "" {
		actBuilder.WriteString(fmt.Sprintf("【玩家行动或言论】: %s", newAction))
	}

	if actBuilder.Len() > 0 {
		messages = append(messages, LLMMessage{
			Role:    "user",
			Content: actBuilder.String(),
		})
	}

	return messages
}

func ParseChoicesFromText(text string) []string {
	cleanRawJSON := func(s string) string {
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		return strings.TrimSpace(s)
	}

	start := strings.Index(text, "<choices>")
	if start != -1 {
		var raw string
		end := strings.Index(text, "</choices>")
		if end != -1 && end > start {
			raw = text[start+len("<choices>") : end]
		} else {
			raw = text[start+len("<choices>"):]
		}
		raw = cleanRawJSON(raw)
		if bStart := strings.Index(raw, "["); bStart != -1 {
			if bEnd := strings.LastIndex(raw, "]"); bEnd > bStart {
				raw = raw[bStart : bEnd+1]
			}
		}

		var choices []string
		if err := json.Unmarshal([]byte(raw), &choices); err == nil && len(choices) > 0 {
			var cleaned []string
			for _, c := range choices {
				c = strings.TrimSpace(c)
				if c != "" {
					cleaned = append(cleaned, c)
				}
			}
			if len(cleaned) > 0 {
				return cleaned
			}
		}
	}

	// Fallback: parse markdown numbered choices
	lines := strings.Split(text, "\n")
	var mdChoices []string
	reNumbered := regexp.MustCompile(`^[0-9]+[.\-、]\s*(.+)`)
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if m := reNumbered.FindStringSubmatch(l); len(m) > 1 {
			c := strings.TrimSpace(m[1])
			if c != "" && len(c) < 60 && !strings.HasPrefix(c, "<") {
				mdChoices = append(mdChoices, c)
			}
		}
	}
	if len(mdChoices) >= 2 && len(mdChoices) <= 6 {
		return mdChoices
	}

	return nil
}

type NPCDelta struct {
	NPCName        string `json:"npc_name"`
	HPDelta        int    `json:"hp_delta,omitempty"`
	AffectionDelta int    `json:"affection_delta,omitempty"`
	FearDelta      int    `json:"fear_delta,omitempty"`
	ObedienceDelta int    `json:"obedience_delta,omitempty"`
	TrustDelta     int    `json:"trust_delta,omitempty"`
	Mood           string `json:"mood,omitempty"`
}

type StateUpdate struct {
	Location     string          `json:"location,omitempty"`
	LocationNote string          `json:"location_note,omitempty"`
	HPDelta      int             `json:"hp_delta,omitempty"`
	GoldDelta    int             `json:"gold_delta,omitempty"`
	ItemAdd      string          `json:"item_add,omitempty"`
	ItemRemove   string          `json:"item_remove,omitempty"`
	NPCDelta     *NPCDelta       `json:"npc_delta,omitempty"`
	NPCMoves     []model.NPCMove `json:"npc_moves,omitempty"`
}

func ParseStateUpdate(text string) *StateUpdate {
	cleanRawJSON := func(s string) string {
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		return strings.TrimSpace(s)
	}

	start := strings.Index(text, "<state_update>")
	if start != -1 {
		var raw string
		end := strings.Index(text, "</state_update>")
		if end != -1 && end > start {
			raw = text[start+len("<state_update>") : end]
		} else {
			raw = text[start+len("<state_update>"):]
		}
		raw = cleanRawJSON(raw)
		if bStart := strings.Index(raw, "{"); bStart != -1 {
			if bEnd := strings.LastIndex(raw, "}"); bEnd > bStart {
				raw = raw[bStart : bEnd+1]
			}
		}

		var update StateUpdate
		if err := json.Unmarshal([]byte(raw), &update); err == nil {
			return &update
		}
	}
	return nil
}

func CleanDisplayNarrative(text string) string {
	t := text

	for {
		start := strings.Index(t, "<choices>")
		if start == -1 {
			break
		}
		end := strings.Index(t, "</choices>")
		if end != -1 && end > start {
			t = t[:start] + t[end+len("</choices>"):]
		} else {
			t = t[:start]
		}
	}

	for {
		start := strings.Index(t, "<state_update>")
		if start == -1 {
			break
		}
		end := strings.Index(t, "</state_update>")
		if end != -1 && end > start {
			t = t[:start] + t[end+len("</state_update>"):]
		} else {
			t = t[:start]
		}
	}

	t = strings.TrimSpace(t)

	// Clean trailing choice titles or dividers like --- **当前可行动选项：**
	trailingBadges := []string{
		"**当前可行动选项：**",
		"**当前可行动选项**",
		"**行动选项：**",
		"**行动选项**",
		"**行动建议：**",
		"**行动建议**",
		"当前可行动选项：",
		"当前可行动选项",
		"行动选项：",
		"行动建议：",
		"可行动选项：",
		"---",
		"***",
		"___",
	}

	for {
		changed := false
		t = strings.TrimSpace(t)
		for _, b := range trailingBadges {
			if strings.HasSuffix(t, b) {
				t = strings.TrimSuffix(t, b)
				changed = true
				break
			}
		}
		if !changed {
			break
		}
	}

	return strings.TrimSpace(t)
}
