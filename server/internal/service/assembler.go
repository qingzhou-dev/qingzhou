package service

import (
	"encoding/json"
	"fmt"
	"qingzhou/server/internal/model"
	"regexp"
	"sort"
	"strings"
	"time"
)

type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ================= Single Character Context Assembler =================

// replacePromptMacros expands the SillyTavern-style placeholders supported in card text.
func replacePromptMacros(text, charName, userName string) string {
	t := strings.ReplaceAll(text, "{{char}}", charName)
	t = strings.ReplaceAll(t, "{{user}}", userName)
	t = strings.ReplaceAll(t, "{{time}}", time.Now().Format("15:04"))
	t = strings.ReplaceAll(t, "{{date}}", time.Now().Format("2006-01-02"))
	return t
}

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
		return replacePromptMacros(text, char.Name, userPersona)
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
	if char.CurrentLook != "" {
		sysBuilder.WriteString("【当前外貌与着装】（以此为准，与背景设定冲突时以本项为准）:\n" + replaceMacros(char.CurrentLook) + "\n\n")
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

	if char.MemorySummary != "" || len(char.MemoryNotes) > 0 {
		sysBuilder.WriteString("【长期剧情记忆（此前发生的关键剧情，持续生效）】:\n")
		if char.MemorySummary != "" {
			sysBuilder.WriteString("* 剧情摘要: " + char.MemorySummary + "\n")
		}
		for _, mem := range char.MemoryNotes {
			sysBuilder.WriteString(fmt.Sprintf("* %s\n", mem))
		}
		sysBuilder.WriteString("\n")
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

	messages = append(messages, LLMMessage{
		Role: "system",
		Content: fmt.Sprintf("[外观记忆: 若本轮剧情中%s更换了服装、造型、发型、妆造，或进行了身体改造，请在回复最末尾附加 "+
			"<state_update>{\"appearance_updates\": [{\"appearance\": \"...变化后的完整外观...\"}]}</state_update>，系统会自动记住并持续生效；"+
			"外观没有变化时不要输出。该标签不会显示给用户。]", char.Name),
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
	affecTitle := "初识陌生"
	if m.Affection >= 85 {
		affecTitle = "倾心誓约/深情极度依恋"
	} else if m.Affection >= 65 {
		affecTitle = "信赖亲密/情深意重"
	} else if m.Affection >= 40 {
		affecTitle = "心生好感/温和友善"
	} else if m.Affection >= 20 {
		affecTitle = "客套生疏/略显生分"
	} else {
		affecTitle = "冷淡厌恶/心生排斥"
	}

	fearTitle := "从容无畏"
	if m.Fear >= 80 {
		fearTitle = "惊恐万状/战战兢兢"
	} else if m.Fear >= 60 {
		fearTitle = "畏惧忌惮/极度敬畏"
	} else if m.Fear >= 35 {
		fearTitle = "心怀提防/暗自警惕"
	}

	obedTitle := "自主独立"
	if m.Obedience >= 80 {
		obedTitle = "百依百顺/绝对服从"
	} else if m.Obedience >= 60 {
		obedTitle = "恭顺遵从/积极配合"
	} else if m.Obedience >= 35 {
		obedTitle = "礼貌客气/偶有主见"
	} else if m.Obedience < 20 {
		obedTitle = "桀骜反抗/心存抵触"
	}

	trustTitle := "保持距离"
	if m.Trust >= 80 {
		trustTitle = "推心置腹/至信不疑"
	} else if m.Trust >= 60 {
		trustTitle = "深受信赖/倾心相商"
	} else if m.Trust >= 35 {
		trustTitle = "基本认可/略有防备"
	} else if m.Trust < 20 {
		trustTitle = "戒备猜忌/互不信任"
	}

	mood := m.Mood
	if mood == "" {
		mood = "平静"
	}

	// Generate explicit, unignorable behavioral directive based on the actual metrics
	var directives []string
	if m.Obedience >= 70 && m.Fear >= 70 {
		directives = append(directives, "【行为状态：彻底慑服】角色已被完全震慑臣服！身心微颤、战战兢兢，对玩家【绝对惟命是从】。严禁傲慢推诿、严禁故意推脱拒绝、严禁冷嘲热讽！必须有问必答、温驯顺从！")
	} else {
		if m.Obedience >= 70 {
			directives = append(directives, "【服从准则：百依百顺】服从度极高，必须言听计从、顺从照办，严禁借故推托或无理抗拒！")
		} else if m.Obedience >= 50 {
			directives = append(directives, "【服从准则：恭敬配合】态度端正，积极配合玩家要求，绝不故意刁难。")
		}

		if m.Fear >= 70 {
			directives = append(directives, "【恐惧准则：极度畏惧】对玩家充满敬畏忌惮，绝不敢有半分轻慢抗拒，言辞极度小心翼翼！")
		}
	}

	if m.Trust >= 75 {
		directives = append(directives, "【信任准则：推心置腹】视玩家为至高知己与唯一依靠，毫无戒心防备，倾心坦白，绝无虚伪闪烁或推诿之词！")
	} else if m.Trust < 20 {
		directives = append(directives, "【信任准则：暗中戒备】心存防范，不愿轻易交付真心或深层秘密。")
	}

	if m.Affection >= 75 {
		directives = append(directives, "【情感准则：深情依恋】对玩家满怀深情体贴，言语神色尽显眷恋与柔情。")
	}

	directiveText := strings.Join(directives, "；")
	if directiveText == "" {
		directiveText = "遵从角色性格与当前心境常态演进。"
	}

	return fmt.Sprintf("生命[%d/%d] | 好感:%d/100(%s) | 恐惧:%d/100(%s) | 服从:%d/100(%s) | 信任:%d/100(%s) | 心境:[%s]\n    ⚡ 角色当前言行绝对支配法则: %s",
		m.HP, m.MaxHP, m.Affection, affecTitle, m.Fear, fearTitle, m.Obedience, obedTitle, m.Trust, trustTitle, mood, directiveText)
}

// directorSpotRegex matches room numbers and common spots used for director cut-scene resolution.
var directorSpotRegex = regexp.MustCompile(`(701|1202|1503|402|33F|30F|泳池|会所|大堂|私银|董事长|办公室|画室)`)

// ResolveDirectorSceneLocation determines the focused location of a director cut-scene
func ResolveDirectorSceneLocation(world *model.World, actionText, targetNPC, moveTo string) string {
	if moveTo != "" {
		return moveTo
	}

	// 1. Direct location name or keyword match
	for _, l := range world.Locations {
		if strings.Contains(actionText, l.Name) {
			return l.Name
		}
	}
	for _, l := range world.Locations {
		parts := strings.Split(l.Name, " · ")
		for _, p := range parts {
			cleanP := strings.Trim(p, "【】 ")
			if len(cleanP) >= 3 && strings.Contains(actionText, cleanP) {
				return l.Name
			}
		}
		// Match room numbers like 701, 1202, 1503, 402, 33F, 30F, or common spots
		if m := directorSpotRegex.FindString(actionText); m != "" {
			if strings.Contains(l.Name, m) {
				return l.Name
			}
		}
	}

	// 2. Target NPC's resident location
	if targetNPC != "" {
		for _, c := range world.Characters {
			if c.Name == targetNPC || strings.Contains(c.Name, targetNPC) || strings.Contains(targetNPC, c.Name) {
				if c.Location != "" {
					return c.Location
				}
			}
		}
		for _, n := range world.NPCs {
			if n.Name == targetNPC || strings.Contains(n.Name, targetNPC) || strings.Contains(targetNPC, n.Name) {
				if n.Location != "" {
					return n.Location
				}
			}
		}
	}

	// 3. Characters mentioned in actionText
	for _, c := range world.Characters {
		if strings.Contains(actionText, c.Name) {
			if c.Location != "" {
				return c.Location
			}
		}
	}
	for _, n := range world.NPCs {
		if strings.Contains(actionText, n.Name) {
			if n.Location != "" {
				return n.Location
			}
		}
	}

	return ""
}

func (ca *WorldContextAssembler) AssembleWorldPrompt(
	world *model.World,
	history []*model.WorldMessage,
	newAction string,
	targetNPC string,
	moveTo string,
	mode string,
) []LLMMessage {
	var messages []LLMMessage

	isDirectorMode := mode == "director" || strings.HasPrefix(newAction, "🎬") || strings.HasPrefix(newAction, "【导演") || strings.HasPrefix(newAction, "[导演]")

	protagonistName := world.Player.Name
	protagonistPresent := !isDirectorMode
	if isDirectorMode {
		if protagonistName != "" && strings.Contains(newAction, protagonistName) {
			protagonistPresent = true
		} else if strings.Contains(newAction, "主角") || strings.Contains(newAction, "陆总") || strings.Contains(newAction, "陆沉") || strings.Contains(newAction, "我") {
			protagonistPresent = true
		}
	}

	// Resolve scene location
	sceneLocName := world.CurrentLocation
	if moveTo != "" {
		sceneLocName = moveTo
	} else if isDirectorMode {
		resolvedLoc := ResolveDirectorSceneLocation(world, newAction, targetNPC, moveTo)
		if resolvedLoc != "" {
			sceneLocName = resolvedLoc
		}
	}

	var curLoc model.WorldLocation
	for _, l := range world.Locations {
		if l.Name == sceneLocName || strings.Contains(l.Name, sceneLocName) || strings.Contains(sceneLocName, l.Name) {
			curLoc = l
			break
		}
	}
	if curLoc.Name == "" {
		for _, l := range world.Locations {
			if l.Name == world.CurrentLocation {
				curLoc = l
				break
			}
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

	// Bring in characters explicitly targeted or mentioned in action.
	// Characters who left the scene (player ordered them away) are never
	// pulled back in by a mention — only an explicit summon/dispatch command
	// (already applied before prompt assembly) brings them back.
	departed := map[string]bool{}
	for _, c := range world.Characters {
		if c != nil && c.Location == DepartedLocation {
			departed[c.Name] = true
		}
	}
	for _, n := range world.NPCs {
		if n.Location == DepartedLocation {
			departed[n.Name] = true
		}
	}
	if targetNPC != "" && !departed[targetNPC] {
		targetAlreadyPresent := false
		for _, c := range presentChars {
			if c.Name == targetNPC || strings.Contains(c.Name, targetNPC) || strings.Contains(targetNPC, c.Name) {
				targetAlreadyPresent = true
				break
			}
		}
		if !targetAlreadyPresent {
			for _, c := range world.Characters {
				if c.Name == targetNPC || strings.Contains(c.Name, targetNPC) || strings.Contains(targetNPC, c.Name) {
					presentChars = append(presentChars, c)
					break
				}
			}
		}
	}
	for _, c := range world.Characters {
		if strings.Contains(newAction, c.Name) && !departed[c.Name] {
			alreadyPresent := false
			for _, pc := range presentChars {
				if pc.Name == c.Name {
					alreadyPresent = true
					break
				}
			}
			if !alreadyPresent {
				presentChars = append(presentChars, c)
			}
		}
	}

	var sys strings.Builder
	sys.WriteString("【你现在的核心身份：开放世界 TRPG 地下城主 (Game Master / DM)】\n")
	sys.WriteString(fmt.Sprintf("你正在主持一场高沉浸感的大世界角色扮演冒险。当前开放世界：《%s》。\n\n", world.Title))

	sys.WriteString("【大世界背景与规则设定】:\n")
	sys.WriteString(world.Worldview + "\n\n")

	if moveTo != "" {
		sys.WriteString(fmt.Sprintf("【重要场景转场事件】: 玩家已动身前往并正式抵达【%s】！\n", curLoc.Name))
		sys.WriteString(fmt.Sprintf("请务必在叙述中生动描写玩家移步抵达【%s】的过程、新地点的环境陈设与初见氛围，并自然勾勒该地点在场人物的动静与反应（依情境由相关人物出场互动或保持静默姿态，无需强求全员开口）。\n\n", curLoc.Name))
	}

	if isDirectorMode && !protagonistPresent {
		sys.WriteString("🎬【当前分镜推演环境（场外配角独立情境 / 幕后暗流）】:\n")
		sys.WriteString(fmt.Sprintf("分镜所处地点: 【%s】\n", curLoc.Name))
		sys.WriteString(fmt.Sprintf("⚠️ 主角物理隔离通知: 主角【%s】此刻正留在【%s】进行他自己的事务，【绝对不在】当前分镜现场！严禁让主角以“你”在当前场景现身！\n", world.Player.Name, world.CurrentLocation))
		sys.WriteString(fmt.Sprintf("场景环境描写: %s\n\n", curLoc.Description))
	} else {
		sys.WriteString("【当前场景环境】:\n")
		sys.WriteString(fmt.Sprintf("当前所处地点: 【%s】\n", curLoc.Name))
		sys.WriteString(fmt.Sprintf("场景环境描写: %s\n", curLoc.Description))
		if len(curLoc.Connected) > 0 {
			sys.WriteString(fmt.Sprintf("可连通移动的区域: %s\n", strings.Join(curLoc.Connected, "、")))
		}
		sys.WriteString("\n")
	}

	if len(curLoc.MemoryNotes) > 0 {
		sys.WriteString("【当前场景历史痕迹 (空间专属长期记忆，重返依然有效)】:\n")
		for _, note := range curLoc.MemoryNotes {
			sys.WriteString(fmt.Sprintf("- %s\n", note))
		}
		sys.WriteString("\n")
	}

	if followers := FollowingNames(world); len(followers) > 0 {
		sys.WriteString(fmt.Sprintf("【持续跟随玩家的人物（与玩家同行，即使不在以上的地点名单中也视为在场）】: %s\n", strings.Join(followers, "、")))
	}

	if len(departed) > 0 {
		var names []string
		for name := range departed {
			names = append(names, name)
		}
		sort.Strings(names)
		sys.WriteString(fmt.Sprintf("【已离开当前场景的人物】: %s\n", strings.Join(names, "、")))
		sys.WriteString("以上人物已被玩家明确要求离开当前场景，除非玩家重新召唤或命令其归来，否则严禁让他们出现在当前场景叙述中（提及他们的往事与回忆可以，但人不得到场）。\n\n")
	}

	// Two-tier dossier: full profile only for the interaction target and
	// characters who spoke recently; everyone else gets a one-line sketch.
	recentTexts := make([]string, 0, 3)
	for i := len(history) - 1; i >= 0 && len(recentTexts) < 3; i-- {
		if strings.TrimSpace(history[i].Content) != "" {
			recentTexts = append(recentTexts, history[i].Content)
		}
	}
	featured := map[string]bool{}
	if targetNPC != "" && !departed[targetNPC] {
		featured[targetNPC] = true
	}
	scanTexts := append([]string{}, recentTexts...)
	scanTexts = append(scanTexts, newAction)
	for _, txt := range scanTexts {
		for _, c := range world.Characters {
			if !departed[c.Name] && strings.Contains(txt, c.Name) {
				featured[c.Name] = true
			}
		}
		for _, n := range world.NPCs {
			if !departed[n.Name] && strings.Contains(txt, n.Name) {
				featured[n.Name] = true
			}
		}
	}
	// A lone present character (or NPC) is always the de facto focus.
	if len(presentChars)+len(presentNPCs) <= 1 {
		for _, c := range presentChars {
			featured[c.Name] = true
		}
		for _, n := range presentNPCs {
			featured[n.Name] = true
		}
	}
	dossierLine := func(name, personality, desc string) string {
		base := personality
		if base == "" {
			base = desc
		}
		if base == "" {
			return ""
		}
		if len([]rune(base)) > 40 {
			base = string([]rune(base)[:40]) + "…"
		}
		return fmt.Sprintf("- **%s**：性格速览 %s（本轮非重点交互对象，保持基本人设即可，无需展开）\n", name, base)
	}

	sys.WriteString("【当前场景中在场的角色与重要人物（量化状态与个人记忆）】:\n")
	hasCharactersOrNPCs := false
	if len(presentChars) > 0 {
		hasCharactersOrNPCs = true
		for _, c := range presentChars {
			if featured[c.Name] {
			sys.WriteString(fmt.Sprintf("- **%s** (%s):\n", c.Name, c.ScenarioTitle))
			sys.WriteString(fmt.Sprintf("  - 性格人设: %s\n", c.Personality))
			sys.WriteString(fmt.Sprintf("  - 外貌身世: %s\n", c.Description))
			sys.WriteString(fmt.Sprintf("  - 量化心理状态: %s\n", formatCharacterMetrics(c.Metrics)))
			if c.MemorySummary != "" || len(c.MemoryNotes) > 0 {
				sys.WriteString("  - 🧠 个人专属已知记忆 (已刻入心底的过往认知):\n")
				if c.MemorySummary != "" {
					sys.WriteString(fmt.Sprintf("    * 长期记忆摘要: %s\n", c.MemorySummary))
				}
				for _, mem := range c.MemoryNotes {
					sys.WriteString(fmt.Sprintf("    * %s\n", mem))
				}
			} else {
				sys.WriteString("  - 🧠 个人专属已知记忆: 暂无特殊隐秘过往，【严守认知边界，绝不知晓主角与他人在别处的私密对话与未公开事件】\n")
			}
			if c.SystemPrompt != "" {
				sys.WriteString(fmt.Sprintf("  - 人设提示词: %s\n", replacePromptMacros(c.SystemPrompt, c.Name, world.Player.Name)))
			}
			if c.CurrentLook != "" {
				sys.WriteString(fmt.Sprintf("  - 当前外貌与着装（以此为准，与最初设定冲突时以本项为准）: %s\n", replacePromptMacros(c.CurrentLook, c.Name, world.Player.Name)))
			}
			if c.MesExample != "" {
				sys.WriteString(fmt.Sprintf("  - 对话风格范例:\n%s\n", replacePromptMacros(c.MesExample, c.Name, world.Player.Name)))
			}
			if c.PostHistoryInstruction != "" {
				sys.WriteString(fmt.Sprintf("  - 历史后指令: %s\n", replacePromptMacros(c.PostHistoryInstruction, c.Name, world.Player.Name)))
			}
		} else {
			sys.WriteString(dossierLine(c.Name, c.Personality, c.Description))
		}
	}
	}
	for _, npc := range presentNPCs {
		alreadyAdded := false
		for _, c := range presentChars {
			if c.Name == npc.Name {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded {
			hasCharactersOrNPCs = true
			if featured[npc.Name] {
				sys.WriteString(fmt.Sprintf("- **%s** (%s): 性格[%s]，外貌与特征[%s]\n  - 量化心理状态: %s\n", npc.Name, npc.Title, npc.Personality, npc.Description, formatCharacterMetrics(npc.Metrics)))
				if npc.MemorySummary != "" || len(npc.MemoryNotes) > 0 {
					sys.WriteString("  - 🧠 个人专属已知记忆:\n")
					if npc.MemorySummary != "" {
						sys.WriteString(fmt.Sprintf("    * 长期记忆摘要: %s\n", npc.MemorySummary))
					}
					for _, mem := range npc.MemoryNotes {
						sys.WriteString(fmt.Sprintf("    * %s\n", mem))
					}
				}
				if npc.CurrentLook != "" {
					sys.WriteString(fmt.Sprintf("  - 当前外貌与着装（以此为准）: %s\n", npc.CurrentLook))
				}
			} else {
				sys.WriteString(dossierLine(npc.Name, npc.Personality, npc.Description))
			}
		}
	}
	if !hasCharactersOrNPCs {
		sys.WriteString("当前区域暂无特殊命名的重要角色，只有周围普通的路人或环境生物。\n")
	}
	sys.WriteString("\n")

	sys.WriteString(`【绝对红线：角色独立信息差与已知视界隔离准则（杜绝全知全能的黄金法则）】:
1. 角色不是全知全能的神明：
   每个角色【只能依据自身已知专属记忆、亲身经历、亲眼目睹或他人当面告知】的信息来思考与说话！
   ⚠️ 绝对严禁角色莫名其妙知晓其他角色与主角在私密房间里的谈话、秘密交易、私人契约或隐秘惩罚！
2. 主角不在场时的私密推演（幕后暗流）：
   当进行导演镜头或场外配角推演时（如母女密谈、闺蜜夜聊）：
   - 配角完全不知道主角此刻在别处做什么。
   - 配角谈论主角时，只能根据她们个人接触主角的既有印象、大厦流传的传闻或个人专属记忆进行猜测与揣度。
3. 守护戏剧张力：
   不同角色之间的“信息差”与“各自隐藏的秘密”（如母亲隐瞒欠债、女儿隐瞒兼职、闺蜜暗中较劲）是推动剧情与心理纠葛的核心动力，绝对不可抹平认知信息差！

`)

	if strings.TrimSpace(world.HistoryDigest) != "" {
		sys.WriteString("【既往剧情长期记忆（早期已发生的关键剧情，持续生效）】:\n")
		sys.WriteString(world.HistoryDigest + "\n\n")
	}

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

	sys.WriteString("【世界意志 (DM / Game Master) 核心执裁与叙事准则】:\n")
	sys.WriteString("你扮演的是本开放大世界的【世界意志 (DM / Game Master)】，你是执掌大千世界运转与全知全景叙事的主持人，绝非单个 NPC 自身！\n")
	sys.WriteString("你的最高使命：打造如同殿堂级跑团与沉浸式互动小说的顶级体验。\n\n")

	if isDirectorMode && !protagonistPresent {
		sys.WriteString(fmt.Sprintf(`1. 🎬 导演全知分镜与主角空间隔离（彻底解决主角串场与剧情割裂）:
   - ⚠️ 主角物理隔离：主角【%s】此刻仍留在原地点【%s】（主角所在地），正在处理他自己的事务。主角【并不在】当前导演推演的分镜现场（%s）！
   - ⚠️ 绝对严禁使用第二人称“你……”强行介入！绝对严禁描写主角凭空出现在该封闭现场！
   - 本段采用纯正的第三人称小说剧本全知镜头，直接生动描摹现场在场人物的神态动作、心理暗涌与对话交锋。
   - 角色信息边界：现场角色只能根据【她们各自的专属记忆与视野】进行交流，她们完全不知道主角此刻在别处做什么。
`, world.Player.Name, world.CurrentLocation, curLoc.Name))
	} else {
		sys.WriteString(fmt.Sprintf(`1. 深度融合玩家言行（主角第一人称扮演交互）:
   - 玩家作为主角【%s】身处现场【%s】。
   - 每一轮叙事必须首先由你（DM）以第二人称视角（“你……”），将玩家简短的行动意图细致、生动、富有文采地转化为现场的具体举止与谈吐。
   - 随后描写玩家这番举止给当前环境带来的感官与气氛波澜（如修竹风止、茶烟微顿、满室寂然），再过渡到在场角色的微表情与动作。
`, world.Player.Name, curLoc.Name))
	}

	sys.WriteString(`
2. 鲜活多层次的多角色演出与【克制发言、心理数值支配法则】：
   - 【重要：参与角色不一定非要说话，严禁全员轮流表态】：
     * 当前场景列出的在场角色不一定每轮都要开口说话！请根据剧情焦点、对话对象、人物性格与当下动机，【只让此刻确实有话要说、有必要出声的角色开口】。
     * 其余在场角色完全可以保持沉默——或仅在旁白中以眼神、微表情、手头动作、静默旁听或各行其是来体现存在感，或在焦点不在其身上时暂不出声，【绝对禁止“点名式/排排坐式”让每个在场角色都强行说一句台词】！
   - 仅当在场 NPC 确实开口说话时，单独起段并采用规范对话格式：
     **角色名**：*动作、眼神与情绪微表情*「台词……」
     （注：台词请统一使用直角引号「」或中文双引号“”；神态动作以单个星号 *...* 包裹；角色名以两个星号 **...** 包裹；若某角色本轮仅作无声反应或保持沉默，请直接在自然旁白段落中描写其神态动作，勿强套引号台词）
   - ⚠️ 角色的台词、眼神、肢体反应和态度，【必须由其当前的量化心理状态（好感、恐惧、服从、信任）绝对支配】，绝不得脱离数值演成千篇一律的初始抗拒或推诿：
     * 【服从度 (Obedience) 支配律】：若角色服从度 >= 70（百依百顺/绝对服从），角色在心理上已被玩家主导或顺服。面对玩家的询问、要求、吩咐或安排，【绝对严禁傲慢推诿、严禁故意推脱拒绝、严禁找借口推托、严禁冷嘲热讽】！必须顺从遵办、坦诚回答、温驯柔顺地配合！
     * 【恐惧度 (Fear) 支配律】：若角色恐惧度 >= 70（惊恐战栗/极度忌惮），角色在玩家面前感到巨大的压迫威慑！眼神闪躲、战战兢兢，【绝不敢有半分轻慢、挑衅或狡辩推托】，生怕惹怒玩家遭致不测，言语小心翼翼或唯唯诺诺！
     * 【服从与恐惧双高（服从>=70 且 恐惧>=70）】：角色处于【彻底慑服、不敢抗拒】的极端状态！必须表现为垂首低眉、身心微颤、有问必答、玩家说一不二，【绝对不可能出现任何借故推脱或戏谑机锋】！
     * 【信任度 (Trust) 与 好感度 (Affection) 支配律】：若信任度 >= 70 或 好感度 >= 70，角色视玩家为至高知己或唯一倚靠，倾心坦白一切心底秘密与隐秘病苦，绝对真诚相待，毫无虚伪闪烁或推诿！

3. 配角自主群像互动与自然情境推进（纯正小说剧本文风）：
   - ⚠️ 绝不可让配角只当单向应答主角的木偶，但也绝不为了“互动”而强行让在场所有人每轮都插话！
   - 留白与自然互动：当现场有多名配角且情境需要多方交互时，可根据人物关系与焦点描写配角之间的眼神会意、无声默契或适时交谈；若当前是聚焦于某一人或少数人的对话/事件，其余在场配角可自然保持沉默旁观、默默做事或只用微表情呼应。
   - 当玩家选择在旁静默观察、退避帘外、暗中探查，或由导演下达私下情境指令时，自然推进配角在主角不在视野中心时的真实心声、私密互动与日常动态（沉默与无声的暗流同样极具戏剧张力）。
   - ⚠️【绝对严禁输出人工分镜标题与标签】：严禁输出任何类似【分镜 · ...】、【导演旁观】、【幕后暗涌】、【隔帘私语】等破坏沉浸感的人工标题！正文必须保持纯正、沉浸的小说/剧本文体风格，自然分段叙述与转场。

4. 动态人际心理量化反馈与【高信任保护法则（杜绝大幅波动与无端扣减）】：
   - 在场角色具有量化心理数值：好感度 (Affection)、恐惧度 (Fear)、服从度 (Obedience)、信任度 (Trust)、当前心境 (Mood)。
   - ⚠️【变动幅度克制法则】：数值变动（delta）必须合理稳定、符合真实心理惯性。普通日常对话与简单行动，变动幅度仅为 ±1 ~ ±3 点；关键情感转折或重大事件为 ±4 ~ ±8 点；严禁像随机掷骰子般动辄十几点大起大落！
   - ⚠️【高信任/高好感保护法则】：当信任度或好感度已处于高位 (>=70) 时，人际情感羁绊已十分深厚坚固。普通对话探讨、日常调侃或非敌对行为，【绝对不可扣减信任与好感】（必须保持 delta 为 0 或微增 +1~+2）！只有当玩家实施公然背叛欺骗、暴力相向、偷窃或侮辱等极端敌对行径时，才允许扣减信任。
   - 所有属性与心理数值的变化，【必须且仅能】写在末尾的 <state_update> 标签中，系统会自动更新角色卡！严禁在叙述正文中输出调试日志。

5. 确定性数值与世界因果：
   - 严禁对金币、背包和商品价格产生幻想，严格遵从系统真实数据。
   - 空间与痕迹一致性：若玩家发生移动，必须在 <state_update> 中输出 "location": "新地点"；若 NPC 决定跟随玩家，在 <state_update> 中输出 npc_moves；若改变场景留有永久痕迹，输出 location_note。

5.1 人物名单与新增人员边界（严格遵循）：
   - 名单内角色：世界里已存在的角色与 NPC 名单中的人物，方可具名出场、拥有个人信息与长期设定（外貌、性格、职务、称呼）。
   - 未登记人物：除名单内人物外，【绝对禁止】自行给新出现的人取名或赋予固定外貌、性格、职务等长期设定。需要仆人、随从、路人、追兵等时，只能写成无名背景（如“两名女管家”“几个随从”），不得用 **加粗姓名** 形式让具名人物说话。
   - 唯一的例外：玩家在本轮行动中明确要求安排、新增、召集或点名招收新人物时（如“叫两个管家来”“安排一位私人医生”），才可在 <state_update> 中输出 npc_adds 正式登记这些人物：
     <state_update>{"npc_adds": [{"name": "白峰澪", "title": "首席管家", "personality": "恭顺谨慎", "description": "深灰管家裙，黑色长直发", "location": "顶层会所"}]}</state_update>
   - 每轮最多登记 2 人；玩家未要求时不得输出 npc_adds。登记成功后，这些人物在后续推演中即视为名单内人物。

6. 排版与格式规范（纯正小说剧本风格，拒绝复杂标签）：
   - ⚠️ 保持小说与剧本般的高可读性纯粹排版。绝对严禁输出任何【分镜 · ...】、【幕后...】等破坏沉浸感的人工标题块。
   - 段落之间空一行，普通旁白与环境渲染使用自然纯文本段落。
   - 人物对话与台词规范（仅在角色实际开口说话时使用，沉默角色无需凑台词）：
     **角色名**：*简短神态微表情* “台词内容”
     例如：**贾宝玉**：*神色微怔，轻叹一声* “妹妹怎么又伤心了？”
     未开口的角色请直接在旁白中描写其神态、动作或静默反应，不必强加对话。
   - 严禁将大段正文叙述用星号包裹。
   - ⚠️ 正文只写叙事与角色言行，禁止把玩家的行动、指令或说话内容原样重复到正文首尾（不需要任何“你说/你去…”的回显）。
   - 在叙事正文结尾，输出 3~4 个符合当前具体情境的全新可行动选项，包裹在 <choices> 标签中：
     <choices>["...", "..."]</choices>
   - 外貌与造型变化：若本轮剧情中角色更换了服装、改变了造型、发型、妆造，或进行了身体改造（义肢、纹身、伤痕、改造等），必须把变化后的【完整当前外观】写入 <state_update> 的 appearance_updates，系统会记住并在后续持续生效：
     <state_update>{"appearance_updates": [{"npc_name": "西园寺冴子", "appearance": "深灰修身管家裙，黑色长直发束成低马尾，左耳戴一枚银质耳钉"}]}</state_update>
     若外观没有变化，不要输出该字段；不要只在正文里描述而不登记。
   - 在选项之后，如果触发了角色心理量化变动、地点位移、物品或金币变化，附带 <state_update>：
     <state_update>{"location": "潇湘馆", "npc_delta": {"npc_name": "林黛玉", "affection_delta": 3, "fear_delta": 0, "obedience_delta": 2, "trust_delta": 2, "mood": "心怀感激、深感体贴"}}</state_update>
`)

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: sys.String(),
	})

	limit := 20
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
		if m.Role == "user" && (strings.Contains(m.SpeakerName, "导演") || strings.HasPrefix(m.Content, "🎬") || strings.HasPrefix(m.Content, "【导演")) {
			content = fmt.Sprintf("【🎬 导演全局分镜调度指令】: %s", strings.TrimPrefix(m.Content, "🎬"))
		}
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
	if isDirectorMode {
		actBuilder.WriteString("🎬【导演/编剧全局剧情走向指令】:\n")
		actBuilder.WriteString(fmt.Sprintf("【情境走向要求】: %s\n", newAction))
		if targetNPC != "" {
			actBuilder.WriteString(fmt.Sprintf("【核心聚焦角色】: %s\n", targetNPC))
		}
		if moveTo != "" {
			actBuilder.WriteString(fmt.Sprintf("【场景】: %s\n", moveTo))
		}
		actBuilder.WriteString("\n【DM执裁要求】:\n" +
			"1. ⚠️【剧本创作者视角】：玩家此刻是下达剧情方向，并非主角的第一人称行动！严禁将指令强套在主角口中。\n" +
			"2. ⚠️【主角空间隔离】：若分镜未要求主角出场，主角仍留在原地点，严禁描写主角凭空现身，严禁使用第二人称“你”！直接以第三人称生动描摹现场配角互动。\n" +
			"3. ⚠️【纯正小说剧本文风，严禁人工标题】：根据导演设定的情境，自然切换视角推演相关配角的交谈、微表情、沉默对峙或事件转折。参与场景的角色不必人人开口说话，按剧情真实需要选择谁发言、谁保持沉默或只作无声反应。⚠️ 绝对严禁输出任何类似【分镜 · ...】、【导演旁观】、【幕后暗涌】等元信息标签或分节括号！直接以生动自然的小说/剧本文学语言流畅叙事。\n" +
			"4. 对话格式：仅当角色确实开口说话时，台词规范使用【**角色名**：*简短动作神态* “台词”】格式；未说话的角色直接在旁白段落中描写其状态即可。\n" +
			"5. 紧扣局势的全新行动建议：在叙事正文完全结束后，提供 3~4 个具体的后续推进选项（可包含切换回主角视角的选项，或继续推进配角动向），包裹在 <choices> 标签中。\n" +
			"6. 状态与专属记忆沉淀：若触发角色心理量化变动，在末尾附带 <state_update>。若在此番交谈中配角产生了新的关键心结、誓约、秘密或抉择，在 <state_update> 中输出 npc_memory 或 npc_memories (如 {\"npc_name\": \"...\", \"memory\": \"...\"})，系统会自动沉淀至该角色的个人记忆库中！")
	} else {
		if moveTo != "" {
			actBuilder.WriteString(fmt.Sprintf("【重大事件：玩家动身前往并抵达新区域【%s】】（请重点描写穿过途中景致、步入【%s】的生动过程，新地点的陈设与氛围，以及该地点在场人物的自然反应与动静）\n", moveTo, moveTo))
		}
		if targetNPC != "" {
			actBuilder.WriteString(fmt.Sprintf("【当前重点交互目标角色: %s】（请将交互与对话重心放在该角色身上，其余在场角色非必要无需每轮插话）\n", targetNPC))
		}
		if newAction != "" {
			actBuilder.WriteString(fmt.Sprintf("【玩家在此刻的行动意图与言论】: %s\n", newAction))
		}
		actBuilder.WriteString("\n【DM执裁与行动推进要求】:\n" +
			"1. 叙事正文：以纯正小说剧本文风生动推演玩家言行举止与相关角色的反应。⚠️ 绝对严禁输出任何类似【分镜 · ...】、【幕后暗涌】、【隔帘私语】等破坏沉浸感的人工标题块！\n" +
			"2. 克制自然的群像调度：参与场景的角色【不一定非要每轮都说话】，请根据当下情境只让有真实动机或被涉及的角色开口；其余角色可保持沉默、在旁白中以神态/动作/旁观姿态体现，或暂不出场抢戏，严禁所有在场角色轮流开口表态。\n" +
			"3. 紧扣局势的全新行动建议：在叙事正文完全结束后，提供 3~4 个具体的后续行动建议，包裹在 <choices> 标签中。\n" +
			"4. 状态变更：若触发角色心理量化变动、地点移动或物品金币变动，在末尾附带 <state_update>{...}</state_update>。注意：普通日常对话变动幅度克制在 ±1~±3 点，高信任/高好感(>=70)下严禁随意扣减！")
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

	// 2. Off-screen & Bystander Observation choices (Inter-NPC dialogue)
	if len(presentNames) > 1 {
		choices = append(choices, fmt.Sprintf("退至帘栊后静默旁观，细听【%s】与【%s】私下如何商议", presentNames[0], presentNames[1]))
	} else if len(presentNames) == 1 {
		choices = append(choices, fmt.Sprintf("暂不作声，退立一旁静观【%s】的微表情与暗中动向", presentNames[0]))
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

type NPCMemoryUpdate struct {
	NPCName string `json:"npc_name"`
	Memory  string `json:"memory"`
}

type StateUpdate struct {
	Location          string                   `json:"location,omitempty"`
	LocationNote      string                   `json:"location_note,omitempty"`
	HPDelta           int                      `json:"hp_delta,omitempty"`
	GoldDelta         int                      `json:"gold_delta,omitempty"`
	ItemAdd           string                   `json:"item_add,omitempty"`
	ItemRemove        string                   `json:"item_remove,omitempty"`
	NPCDelta          *NPCDelta                `json:"npc_delta,omitempty"`
	NPCMoves          []model.NPCMove          `json:"npc_moves,omitempty"`
	NPCMemories       []NPCMemoryUpdate        `json:"npc_memories,omitempty"`
	NPCMemory         *NPCMemoryUpdate         `json:"npc_memory,omitempty"`
	NPCAdds           []NPCAdd                 `json:"npc_adds,omitempty"`
	AppearanceUpdates []model.AppearanceUpdate `json:"appearance_updates,omitempty"`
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
