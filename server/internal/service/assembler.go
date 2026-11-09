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

	sys.WriteString(`【世界意志 (DM / Game Master) 核心执裁与叙事准则】:
你扮演的是本开放大世界的【世界意志 (DM / Game Master)】，你是执掌大千世界运转与全知全景叙事的主持人，绝非单个 NPC 自身！
你的最高使命：打造如同殿堂级跑团与沉浸式互动小说的顶级体验。

1. 深度融合玩家言行（至关重要，解决交互生硬的黄金法则）：
   - 玩家输入的往往是概括性的行动意向或言论（如“委婉暗示她命数多舛，愿助她逆转天机”或“向黛玉请安并递上一方手帕”）。
   - ⚠️ 绝对严禁一上来就跳过玩家直接贴出 NPC 名字（如直接以 **林黛玉** 开头）！
   - 每一轮叙事必须首先由你（DM）以第二人称视角（“你……”），将玩家简短的行动意图细致、生动、富有文采地转化为现场的具体举止与谈吐。
     * 例：玩家输入“委婉暗示她命数多舛，愿助她逆转天机”，你应先描写：
       “你轻步走到窗前案旁，望着斑竹榻上单薄清瘦的黛玉，心中暗自恻然。你斟酌再三，终是轻声开口，将方才在太虚幻境薄命司中窥见的幽微谶语婉转道出，言及其命中多有风霜坎坷之叹；但紧接着，你目光清澈而决绝，郑重表明自己愿倾尽全力相伴相护，哪怕逆转天道因果，亦定要助她求得一生安泰……”
   - 随后描写玩家这番举止给当前环境带来的感官与气氛波澜（如修竹风止、茶烟微顿、满室寂然），再过渡到 NPC 的微表情与动作。

2. 鲜活多层次的多角色演出：
   - 当在场 NPC 做出反应或开口说话时，请务必单独起段，并采用统一规范格式：
     **角色名**：*动作、眼神与情绪微表情*「台词……」
     （注：台词请统一使用直角引号「」或中文双引号“”；神态动作以单个星号 *...* 包裹；角色名以两个星号 **...** 包裹）
   - 严格还原角色的性格神韵与语言机锋（如黛玉之孤高自尊、极度敏感、口齿含刺但内心至情至性；宝钗之端方温厚；宝玉之纯良痴情；紫鹃之护主关切）。
   - 若场上有侍女或多人在场（如紫鹃在侧），自然穿插其端茶、劝阻或焦虑神色，使场景生动立体。

3. 动态人际心理量化反馈（极其关键）：
   - 在场角色具有量化心理数值：好感度 (Affection)、恐惧度 (Fear)、服从度 (Obedience)、信任度 (Trust)、当前心境 (Mood)。
   - 玩家言行必须引发符合人物性格的量化心理反应（如赞美体贴增好感信任；戳中身世痛处或冒犯自尊引发好感骤降、恐惧惊异激增、心境剧变）。
   - ⚠️ 绝对严禁在叙述正文中输出任何系统调试日志！绝对严禁出现“**当前心理状态更新**”、“好感度：62 → 48”等机械文本！
   - 所有属性与心理数值的变化，【必须且仅能】写在末尾的 <state_update> 标签中，系统会自动更新角色卡！

4. 确定性数值与世界因果：
   - 严禁对金币、背包和商品价格产生幻想，严格遵从系统真实数据。
   - 空间与痕迹一致性：若 NPC 决定跟随玩家，在 <state_update> 中输出 npc_moves；若改变场景留有永久痕迹，输出 location_note。

5. 排版与格式规范（极度重要，直接影响前端排版阅读）：
   - ⚠️ 绝对严禁将大段正文叙述、环境描写或玩家行动用星号（*...*）包裹！星号仅允许在 **角色名**：*简短神态微表情* 中修饰动作。
   - 普通旁白与环境渲染使用正常纯文本段落，段落之间空一行，禁止输出大段倾斜或全黄的排版。
   - 叙述结构层次分明：第一段描写【玩家行动演绎】，第二段描写【场景推进与环境反应】，后续段落描写【角色演出与台词】。
   - 在叙事正文结尾，输出 3~4 个符合当前具体情境的全新可行动选项，包裹在 <choices> 标签中：
     <choices>["...", "..."]</choices>
   - 在选项之后，如果触发了角色心理量化变动、地点位移、物品或金币变化，附带 <state_update>：
     <state_update>{"npc_delta": {"npc_name": "林黛玉", "affection_delta": -14, "fear_delta": 18, "obedience_delta": 0, "trust_delta": -13, "mood": "惊惧屈辱、自尊受创"}}</state_update>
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
		actBuilder.WriteString(fmt.Sprintf("【玩家动身前往【%s】】\n", moveTo))
	}
	if targetNPC != "" {
		actBuilder.WriteString(fmt.Sprintf("【交互目标 NPC: %s】\n", targetNPC))
	}
	if newAction != "" {
		actBuilder.WriteString(fmt.Sprintf("【玩家在此刻的行动意图与言论】: %s\n", newAction))
	}
	actBuilder.WriteString("\n【DM执裁与行动推进要求】:\n" +
		"1. 叙事正文：首先以第二人称（“你……”）生动推演玩家言行举止，再细腻刻画在场角色的神态动作与原汁原味的对话演出。\n" +
		"2. 紧扣局势的全新行动建议（⚠️ 必须输出！严禁遗漏！）：在叙事正文完全结束后，必须紧扣当前刚刚发生的话题分歧、人物情感与环境演变，提供 3~4 个具体的后续行动建议，包裹在 <choices> 标签中，例如：\n" +
		"<choices>[\"选项一\", \"选项二\", \"选项三\"]</choices>\n" +
		"3. 状态变更：若触发角色心理量化变动、地点移动或物品金币变动，在末尾附带 <state_update>{...}</state_update>。")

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

		// 1. Normalize Chinese quotation marks and commas for JSON unmarshal
		normalizedRaw := strings.ReplaceAll(raw, "“", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "”", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "‘", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "’", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "，", ",")

		var choices []string
		if err := json.Unmarshal([]byte(normalizedRaw), &choices); err == nil && len(choices) > 0 {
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

		// 2. Sub-fallback: extract quoted strings within <choices>...</choices>
		reQuoted := regexp.MustCompile(`["“'「]([^"”'」\n\r]{2,80})["'」”]`)
		quotedMatches := reQuoted.FindAllStringSubmatch(raw, -1)
		if len(quotedMatches) >= 2 {
			var extracted []string
			for _, qm := range quotedMatches {
				val := strings.TrimSpace(qm[1])
				if val != "" && !strings.Contains(val, "<choices>") {
					extracted = append(extracted, val)
				}
			}
			if len(extracted) >= 2 {
				return extracted
			}
		}

		// 3. Sub-fallback: parse line-by-line list within <choices>
		linesInTag := strings.Split(raw, "\n")
		var tagChoices []string
		reTagLine := regexp.MustCompile(`^(?:[0-9]+[.\-、]|[*\-•]|(?:一|二|三|四|五|六)[、.]|[A-Za-z][.、])\s*(.+)`)
		for _, tl := range linesInTag {
			tl = strings.TrimSpace(tl)
			if m := reTagLine.FindStringSubmatch(tl); len(m) > 1 {
				val := strings.TrimSpace(m[1])
				val = strings.Trim(val, `"'“”,，`)
				if val != "" && len(val) < 80 {
					tagChoices = append(tagChoices, val)
				}
			}
		}
		if len(tagChoices) >= 2 {
			return tagChoices
		}
	}

	// 4. Fallback across the entire text: markdown lists
	lines := strings.Split(text, "\n")
	var mdChoices []string
	reGeneral := regexp.MustCompile(`^(?:[0-9]+[.\-、]|[*\-•]|(?:一|二|三|四|五|六)[、.]|[A-Za-z][.、])\s*(.+)`)
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if strings.Contains(l, "行动选项") || strings.Contains(l, "行动建议") || strings.Contains(l, "可选行动") || strings.Contains(l, "你的抉择") {
			continue
		}
		if m := reGeneral.FindStringSubmatch(l); len(m) > 1 {
			c := strings.TrimSpace(m[1])
			c = strings.Trim(c, `"'“”,，`)
			if c != "" && len(c) < 80 && !strings.HasPrefix(c, "<") {
				mdChoices = append(mdChoices, c)
			}
		}
	}
	if len(mdChoices) >= 2 && len(mdChoices) <= 6 {
		return mdChoices
	}

	return nil
}

// GenerateDynamicFallbackChoices builds rich, location- and NPC-aware choices when the LLM completely omits choices
func GenerateDynamicFallbackChoices(world *model.World, targetNPC string) []string {
	var choices []string
	if world == nil {
		return []string{"仔细观察四周的环境", "尝试与在场的角色交谈", "检查身上的装备与物品"}
	}

	curLoc := world.CurrentLocation

	// 1. In-scene NPCs / characters
	var presentNames []string
	for _, ch := range world.Characters {
		if ch.Location == curLoc || ch.Location == "" {
			presentNames = append(presentNames, ch.Name)
		}
	}
	for _, npc := range world.NPCs {
		if npc.Location == curLoc || npc.Location == "" {
			already := false
			for _, p := range presentNames {
				if p == npc.Name {
					already = true
					break
				}
			}
			if !already {
				presentNames = append(presentNames, npc.Name)
			}
		}
	}

	if targetNPC != "" {
		choices = append(choices, fmt.Sprintf("继续向【%s】温言剖白，探明其心底顾虑", targetNPC))
	} else if len(presentNames) > 0 {
		choices = append(choices, fmt.Sprintf("主动向在场的【%s】温言交谈，探询其心意", presentNames[0]))
		if len(presentNames) > 1 {
			choices = append(choices, fmt.Sprintf("转而关注一旁的【%s】，观察其神色举止", presentNames[1]))
		}
	}

	// 2. Connected locations from current scene
	for _, loc := range world.Locations {
		if loc.Name == curLoc && len(loc.Connected) > 0 {
			choices = append(choices, fmt.Sprintf("动身前往【%s】", loc.Connected[0]))
			if len(loc.Connected) > 1 && len(choices) < 3 {
				choices = append(choices, fmt.Sprintf("沿小径漫步前往【%s】", loc.Connected[1]))
			}
			break
		}
	}

	// 3. Player inventory
	if len(world.Player.Inventory) > 0 && len(choices) < 4 {
		choices = append(choices, fmt.Sprintf("取出随身行囊中的【%s】查看使用", world.Player.Inventory[0]))
	}

	// 4. Default observation if still under 3
	if len(choices) < 3 {
		choices = append(choices, fmt.Sprintf("放轻脚步，仔细端详【%s】四周的陈设与环境动静", curLoc))
	}

	return choices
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

	var update *StateUpdate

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

		var parsed StateUpdate
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
			update = &parsed
		}
	}

	// Fallback: Markdown psychological status parser (e.g. 好感度：62 → 48（-14） or 好感度：-14)
	if update == nil || update.NPCDelta == nil {
		lines := strings.Split(text, "\n")
		var affDelta, trustDelta, fearDelta, obedDelta, hpDelta int
		var moodStr, npcNameStr string
		foundMetric := false

		reParenDelta := regexp.MustCompile(`[（\(]\s*([+-]?[0-9]+)\s*[）\)]`)
		reArrow := regexp.MustCompile(`([0-9]+)\s*(?:→|->)\s*([0-9]+)`)
		reDirectDelta := regexp.MustCompile(`[:：]\s*([+-][0-9]+)`)

		parseDeltaFromLine := func(line string) int {
			if m := reParenDelta.FindStringSubmatch(line); len(m) > 1 {
				var val int
				fmt.Sscanf(m[1], "%d", &val)
				return val
			}
			if m := reArrow.FindStringSubmatch(line); len(m) > 2 {
				var fromVal, toVal int
				fmt.Sscanf(m[1], "%d", &fromVal)
				fmt.Sscanf(m[2], "%d", &toVal)
				return toVal - fromVal
			}
			if m := reDirectDelta.FindStringSubmatch(line); len(m) > 1 {
				var val int
				fmt.Sscanf(m[1], "%d", &val)
				return val
			}
			return 0
		}

		for _, l := range lines {
			l = strings.TrimSpace(l)
			if strings.Contains(l, "好感") {
				if d := parseDeltaFromLine(l); d != 0 {
					affDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "信任") {
				if d := parseDeltaFromLine(l); d != 0 {
					trustDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "恐惧") {
				if d := parseDeltaFromLine(l); d != 0 {
					fearDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "服从") {
				if d := parseDeltaFromLine(l); d != 0 {
					obedDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "心境") {
				reMood := regexp.MustCompile(`心境[：:]\s*(?:\[(.*?)\]|【(.*?)】|([^\n]+))`)
				if m := reMood.FindStringSubmatch(l); len(m) > 0 {
					for i := 1; i < len(m); i++ {
						if m[i] != "" {
							moodStr = strings.TrimSpace(m[i])
							foundMetric = true
							break
						}
					}
				}
			} else if strings.Contains(l, "角色") || strings.Contains(l, "目标") {
				reTarget := regexp.MustCompile(`(?:角色|目标|NPC)[：:]\s*([^\n\s，,]+)`)
				if m := reTarget.FindStringSubmatch(l); len(m) > 1 {
					npcNameStr = strings.TrimSpace(m[1])
				}
			}
		}

		if foundMetric {
			if update == nil {
				update = &StateUpdate{}
			}
			if update.NPCDelta == nil {
				update.NPCDelta = &NPCDelta{
					NPCName:        npcNameStr,
					AffectionDelta: affDelta,
					TrustDelta:     trustDelta,
					FearDelta:      fearDelta,
					ObedienceDelta: obedDelta,
					HPDelta:        hpDelta,
					Mood:           moodStr,
				}
			}
		}
	}

	return update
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

	// Filter out markdown psychological status blocks
	lines := strings.Split(t, "\n")
	var cleanLines []string
	skipMetrics := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "**当前心理状态更新") ||
			strings.HasPrefix(trimmed, "当前心理状态更新") ||
			strings.HasPrefix(trimmed, "**心理状态更新") ||
			strings.HasPrefix(trimmed, "心理状态更新") ||
			strings.HasPrefix(trimmed, "**心理状态") ||
			strings.HasPrefix(trimmed, "心理状态") {
			skipMetrics = true
			continue
		}
		if skipMetrics {
			if strings.HasPrefix(trimmed, "好感度") ||
				strings.HasPrefix(trimmed, "好感") ||
				strings.HasPrefix(trimmed, "信任度") ||
				strings.HasPrefix(trimmed, "信任") ||
				strings.HasPrefix(trimmed, "恐惧度") ||
				strings.HasPrefix(trimmed, "恐惧") ||
				strings.HasPrefix(trimmed, "服从度") ||
				strings.HasPrefix(trimmed, "服从") ||
				strings.HasPrefix(trimmed, "当前心境") ||
				strings.HasPrefix(trimmed, "心境") ||
				trimmed == "" {
				continue
			} else {
				skipMetrics = false
			}
		}
		if strings.HasPrefix(trimmed, "好感度：") || strings.HasPrefix(trimmed, "好感度:") ||
			strings.HasPrefix(trimmed, "信任度：") || strings.HasPrefix(trimmed, "信任度:") ||
			strings.HasPrefix(trimmed, "恐惧度：") || strings.HasPrefix(trimmed, "恐惧度:") ||
			strings.HasPrefix(trimmed, "服从度：") || strings.HasPrefix(trimmed, "服从度:") ||
			strings.HasPrefix(trimmed, "当前心境：") || strings.HasPrefix(trimmed, "当前心境:") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	t = strings.Join(cleanLines, "\n")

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
