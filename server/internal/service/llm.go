package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"qingzhou/server/internal/model"
	"regexp"
	"sort"
	"strings"
	"time"
)

type StreamEvent struct {
	Type    string `json:"type"`              // "delta", "emotion", "done", "error"
	Content string `json:"content,omitempty"` // chunk text
	Emotion string `json:"emotion,omitempty"` // detected emotion
	Error   string `json:"error,omitempty"`
}

type WorldStreamEvent struct {
	Type        string       `json:"type"`                   // "delta", "choices", "state_update", "done", "error"
	Content     string       `json:"content,omitempty"`      // clean narrative chunk
	Choices     []string     `json:"choices,omitempty"`      // action suggestions
	StateUpdate *StateUpdate `json:"state_update,omitempty"` // world state changes
	Error       string       `json:"error,omitempty"`
}

type LLMService struct {
	client *http.Client
}

func NewLLMService() *LLMService {
	return &LLMService{
		client: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

var emotionRegex = regexp.MustCompile(`\[EMOTION:\s*([a-zA-Z_-]+)\]`)

// ================= Single Character Stream =================

func (s *LLMService) StreamResponse(
	ctx context.Context,
	settings *model.Settings,
	char *model.Character,
	messages []LLMMessage,
	eventChan chan<- StreamEvent,
) {
	defer close(eventChan)

	if settings.MockMode || strings.TrimSpace(settings.APIKey) == "" {
		s.streamMockSimulation(ctx, char, messages, eventChan)
		return
	}

	s.streamOpenAI(ctx, settings, messages, eventChan)
}

func (s *LLMService) streamOpenAI(
	ctx context.Context,
	settings *model.Settings,
	messages []LLMMessage,
	eventChan chan<- StreamEvent,
) {
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if !strings.HasSuffix(baseURL, "/v1") && !strings.Contains(baseURL, "/v1/") {
		baseURL += "/v1"
	}
	url := baseURL + "/chat/completions"

	modelName := settings.Model
	if modelName == "" {
		modelName = "deepseek-chat"
	}

	reqBody := map[string]interface{}{
		"model":       modelName,
		"messages":    messages,
		"stream":      true,
		"temperature": settings.Temperature,
		"top_p":       settings.TopP,
	}
	if settings.MaxTokens > 0 {
		reqBody["max_tokens"] = settings.MaxTokens
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		eventChan <- StreamEvent{Type: "error", Error: fmt.Sprintf("Failed to marshal request: %v", err)}
		return
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		eventChan <- StreamEvent{Type: "error", Error: fmt.Sprintf("Failed to create request: %v", err)}
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		eventChan <- StreamEvent{Type: "error", Error: fmt.Sprintf("HTTP request error: %v", err)}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		eventChan <- StreamEvent{
			Type:  "error",
			Error: fmt.Sprintf("LLM API returned status %d: %s", resp.StatusCode, string(body)),
		}
		return
	}

	reader := bufio.NewReader(resp.Body)
	var fullText strings.Builder

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, context.Canceled) {
				if fullText.Len() == 0 {
					eventChan <- StreamEvent{Type: "error", Error: err.Error()}
				}
			}
			break
		}

		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"delta"`
			} `json:"choices"`
		}

		if err := json.Unmarshal([]byte(data), &chunk); err == nil && len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			if content != "" {
				fullText.WriteString(content)
				matches := emotionRegex.FindStringSubmatch(content)
				if len(matches) > 1 {
					eventChan <- StreamEvent{Type: "emotion", Emotion: strings.ToLower(matches[1])}
				}
				eventChan <- StreamEvent{Type: "delta", Content: content}
			}
		}
	}

	allMatches := emotionRegex.FindStringSubmatch(fullText.String())
	detectedEmotion := "neutral"
	if len(allMatches) > 1 {
		detectedEmotion = strings.ToLower(allMatches[1])
	}

	eventChan <- StreamEvent{
		Type:    "done",
		Content: fullText.String(),
		Emotion: detectedEmotion,
	}
}

// CompleteSync performs a non-streaming chat completion and returns the full text.
// Used for auxiliary LLM tasks (memory consolidation) where streaming is unnecessary.
func (s *LLMService) CompleteSync(ctx context.Context, settings *model.Settings, messages []LLMMessage) (string, error) {
	if settings.MockMode || strings.TrimSpace(settings.APIKey) == "" {
		return "（模拟模式）剧情摘要占位文本。", nil
	}

	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if !strings.HasSuffix(baseURL, "/v1") && !strings.Contains(baseURL, "/v1/") {
		baseURL += "/v1"
	}

	modelName := settings.Model
	if modelName == "" {
		modelName = "deepseek-chat"
	}

	reqBody := map[string]interface{}{
		"model":       modelName,
		"messages":    messages,
		"stream":      false,
		"temperature": 0.2,
	}
	if settings.MaxTokens > 0 {
		reqBody["max_tokens"] = settings.MaxTokens
	} else {
		reqBody["max_tokens"] = 512
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(jsonData))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("api returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("api returned no choices")
	}
	return result.Choices[0].Message.Content, nil
}

func (s *LLMService) streamMockSimulation(
	ctx context.Context,
	char *model.Character,
	messages []LLMMessage,
	eventChan chan<- StreamEvent,
) {
	var responses []struct {
		text    string
		emotion string
	}

	switch char.ID {
	case "char_aria":
		responses = []struct {
			text    string
			emotion string
		}{
			{
				text:    "*艾莉亚轻轻合上手中的星图，淡蓝色的魔力微光在指尖如流萤般盘旋。她侧过身，冰蓝色的眼眸里闪过一缕探究的微芒。*\n\n「哼，你的言辞听起来倒还算真挚……在这片被狂暴以太风暴笼罩的高空遗迹里，凡人能活到现在确实是奇迹。既然如此，就在壁炉旁的羊毛毯上坐下吧。不过警告你：别触碰书架第三层的远古符文书，那上面的咒力足以把整座尖塔轰上星空。」",
				emotion: "smug",
			},
			{
				text:    "*法杖顶端的星辰石发出一声低鸣，艾莉亚微微蹙眉，似乎察觉到了云海之下的能量异动。她回过头，神色中透出一丝难得的郑重。*\n\n「星轨正在偏移……你刚才提到的预兆，和七百年前大崩塌前的记载如出一辙。告诉我，在进入尖塔前，你在地表究竟看到了什么异象？」",
				emotion: "thoughtful",
			},
			{
				text:    "*少女法师苍白的脸颊微微泛起一抹不易察觉的浅红，她迅速转过脸去，轻咳了一声掩饰情绪。*\n\n「什、什么叫‘孤独的生活’……？！探索无尽的真理才是一名合格魔导师的使命，谁需要那些吵闹的同伴了！……真是个失礼的家伙，把那边的热红茶递给我！」",
				emotion: "blush",
			},
		}
	case "char_ghost":
		responses = []struct {
			text    string
			emotion string
		}{
			{
				text:    "*幽灵右眼的义眼光圈微缩，扫描数据流在蓝光中一闪而逝。他将战术折刀插回腰带，身体向后靠在斑驳的皮质座椅上。*\n\n「芯片的代码签名核对通过。荒坂这次的安保确实咬得死，不过我的影子节点已经把追查追踪器引向了西区的垃圾填埋场。按老规矩，五万信用点，情报归你，后面的追杀我概不负责。」",
				emotion: "calm",
			},
			{
				text:    "*他突然抬手示意你噤声，两具微型声呐蜂鸟无人机自他的风衣内侧无声滑出，贴着酒吧天花板滑向门外。数秒后，外面传来一声闷响。*\n\n「荒坂的潜伏猎犬。解决了。看来你的脑袋比我想象的值钱得多……要加个保镖套餐吗？打八折。」",
				emotion: "alert",
			},
		}
	default:
		responses = []struct {
			text    string
			emotion string
		}{
			{
				text:    fmt.Sprintf("*%s凝视着你，神态逐渐柔和下来，周围的气氛也随之变得温馨。*\n\n「正如你所说，无论是星辰还是命运，我们总会在旅途的某一处重逢。那么接下来，你打算怎么做呢？」", char.Name),
				emotion: "happy",
			},
			{
				text:    fmt.Sprintf("*%s若有所思地点了点头，手指在桌面上轻轻敲击出节奏。*\n\n「这确实是个前所未闻的提议。既然你已经下定决心，我便与你走这一遭又何妨？」", char.Name),
				emotion: "thoughtful",
			},
		}
	}

	selected := responses[rand.Intn(len(responses))]
	eventChan <- StreamEvent{Type: "emotion", Emotion: selected.emotion}

	runes := []rune(selected.text)
	chunkSize := 3
	for i := 0; i < len(runes); i += chunkSize {
		select {
		case <-ctx.Done():
			return
		default:
		}
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunk := string(runes[i:end])
		eventChan <- StreamEvent{Type: "delta", Content: chunk}
		time.Sleep(20 * time.Millisecond)
	}

	eventChan <- StreamEvent{
		Type:    "done",
		Content: selected.text,
		Emotion: selected.emotion,
	}
}

// ================= Open World Stream =================

func (s *LLMService) StreamWorldResponse(
	ctx context.Context,
	settings *model.Settings,
	world *model.World,
	messages []LLMMessage,
	newAction string,
	targetNPC string,
	moveTo string,
	eventChan chan<- WorldStreamEvent,
) {
	defer close(eventChan)

	if settings.MockMode || strings.TrimSpace(settings.APIKey) == "" {
		s.streamMockWorldSimulation(ctx, world, newAction, targetNPC, moveTo, eventChan)
		return
	}

	s.streamOpenAIWorld(ctx, settings, world, messages, newAction, targetNPC, eventChan)
}

func (s *LLMService) streamOpenAIWorld(
	ctx context.Context,
	settings *model.Settings,
	world *model.World,
	messages []LLMMessage,
	newAction string,
	targetNPC string,
	eventChan chan<- WorldStreamEvent,
) {
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if !strings.HasSuffix(baseURL, "/v1") && !strings.Contains(baseURL, "/v1/") {
		baseURL += "/v1"
	}
	url := baseURL + "/chat/completions"

	modelName := settings.Model
	if world != nil && strings.TrimSpace(world.Model) != "" {
		modelName = strings.TrimSpace(world.Model)
	}
	if modelName == "" {
		modelName = "deepseek-chat"
	}

	reqBody := map[string]interface{}{
		"model":       modelName,
		"messages":    messages,
		"stream":      true,
		"temperature": settings.Temperature,
		"top_p":       settings.TopP,
	}
	if settings.MaxTokens > 0 {
		reqBody["max_tokens"] = settings.MaxTokens
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		eventChan <- WorldStreamEvent{Type: "error", Error: fmt.Sprintf("Failed to marshal request: %v", err)}
		return
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		eventChan <- WorldStreamEvent{Type: "error", Error: fmt.Sprintf("Failed to create request: %v", err)}
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := s.client.Do(req)
	if err != nil {
		eventChan <- WorldStreamEvent{Type: "error", Error: fmt.Sprintf("网络连接或请求异常: %v", err)}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		eventChan <- WorldStreamEvent{
			Type:  "error",
			Error: fmt.Sprintf("大模型服务接口返回异常 (HTTP %d): %s", resp.StatusCode, string(body)),
		}
		return
	}

	reader := bufio.NewReader(resp.Body)
	stream := &contentTagStream{}

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, context.Canceled) {
				if stream.Len() == 0 {
					eventChan <- WorldStreamEvent{Type: "error", Error: err.Error()}
				}
			}
			break
		}

		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"delta"`
			} `json:"choices"`
		}

		if err := json.Unmarshal([]byte(data), &chunk); err == nil && len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			if content != "" {
				if delta, _ := stream.Write(content); delta != "" {
					eventChan <- WorldStreamEvent{Type: "delta", Content: delta}
				}
			}
		}
	}

	rawText := stream.Text()
	cleanContent := StripEchoedAction(CleanDisplayNarrative(rawText), newAction)
	if strings.TrimSpace(cleanContent) == "" {
		eventChan <- WorldStreamEvent{
			Type:  "error",
			Error: "大模型推演未能生成有效内容（可能受模型限流或网络中断影响），请点击重新生成重试",
		}
		return
	}

	choices := ParseChoicesFromText(rawText)
	stateUp := ParseStateUpdate(rawText)

	if len(choices) == 0 {
		choices = GenerateDynamicFallbackChoices(world, targetNPC)
	}

	eventChan <- WorldStreamEvent{
		Type:        "done",
		Content:     cleanContent,
		Choices:     choices,
		StateUpdate: stateUp,
	}
}

func (s *LLMService) streamMockWorldSimulation(
	ctx context.Context,
	world *model.World,
	newAction string,
	targetNPC string,
	moveTo string,
	eventChan chan<- WorldStreamEvent,
) {
	var narrative string
	var choices []string
	var stateUp *StateUpdate

	if moveTo != "" {
		switch moveTo {
		case "酒馆地窖密道":
			narrative = "*你悄然拉开通往地窖的厚重挡板，沿着湿滑的石阶步入地下。*\n\n一股混杂着陈年麦芽与刺骨寒意的冷风扑面而来。两旁的火把早已熄灭，昏暗中，巨大的朗姆酒桶静默地矗立在阴影里。\n\n在最深处被掀翻的木箱后方，一道深邃的远古坑道赫然在目！石壁上生长的幽蓝以太晶石散发着幽微的荧光，脚下的石阶一路延伸向无尽的黑暗深渊。隐约间，一阵低沉如雷鸣的呼啸自坑底深处回荡上来，激起你手臂上一层鸡皮疙瘩。"
			choices = []string{
				"拔出短剑，小心翼翼地沿着以太晶石石阶深入【废弃矮人矿坑底层】",
				"先检查附近的旧酒桶和木箱，搜寻矮人遗留的探险物资",
				"停下脚步，侧耳倾听坑道深处的声音节奏",
				"转身返回【老橡木酒馆大堂】，向麦格老板询问密道的秘密",
			}
			stateUp = &StateUpdate{Location: "酒馆地窖密道"}
		case "废弃矮人矿坑底层":
			narrative = "*你沿着晶石台阶下行了数百步，眼前的视野骤然豁然开朗！*\n\n这是一个极其宏伟的远古地底空洞，头顶悬挂着如钟乳石般巨大的紫蓝色以太结晶簇，荧光如星海般流淌。空气中充满了狂暴魔力的嗡鸣。\n\n空洞正中央矗立着一座古老的黑曜石祭坛，一根三人合抱粗的精金锁链正连接着地心深处的裂隙！突然，一颗足有马车大小的苍白色鳞片在以太光芒中闪现——那是一条沉睡的以太晶龙的尾翼！"
			choices = []string{
				"放轻脚步，绕过祭坛悄悄靠近以太晶簇，采集高品质魔法矿石",
				"仔细观察封印锁链上的古代符文，寻找安全加固或解开封印的线索",
				"屏住呼吸慢慢后退，避免惊醒沉睡的巨兽，退回地窖密道",
			}
			stateUp = &StateUpdate{Location: "废弃矮人矿坑底层", ItemAdd: "以太晶石碎片 x1"}
		case "老橡木酒馆大堂":
			narrative = "*你推门重新回到了温暖喧嚣的老橡木酒馆大堂。*\n\n壁炉的融融暖意瞬间化解了寒气。麦格老板见你回来，爽朗地大笑了一声：\n*「看你这一身凉气！地底下的风头不好受吧？来，先坐下歇口热气！」*\n\n壁炉旁的艾莉亚依旧在查阅古籍，而角落里的幽灵则若有所思地盯了你一眼。"
			choices = []string{
				"走到吧台，向麦格老板汇报地底矿道与龙吟的真相",
				"走向壁炉，向艾莉亚请教以太结晶与封印符文的来历",
				"坐到幽灵身旁，询问他是否愿意联手探索矿道",
			}
			stateUp = &StateUpdate{Location: "老橡木酒馆大堂"}
		case "潇湘馆":
			narrative = "*你穿过曲径通幽的苍苔小径，转入凤尾森森的潇湘馆。*\n\n千竿湘竹在微风中轻摇，筛下一地幽翠清凉。抱厦竹帘低垂，空气中泛着极淡的墨香与人参药气。窗前斑竹榻上，林黛玉素衣简簪，手掩绢帕轻咳数声，那一双似蹙非蹙的罥烟眉微挑，眸光清傲却藏着几分孤清。"
			choices = []string{
				"走上前去向林姑娘施礼请安，询问今日身子可好些",
				"静立案旁，欣赏黛玉桌上未干的诗卷残篇",
				"向紫鹃姑娘讨一盏清茶，温言宽慰黛玉的咳疾",
				"转身动身前往【沁芳亭与沁芳闸】漫步",
			}
			stateUp = &StateUpdate{Location: "潇湘馆"}
		case "怡红院":
			narrative = "*你转过粉油大影壁，步入红香绿玉的怡红院。*\n\n两廊画眉婉转，满室暖香浮动。贾宝玉正披着大红猩猩毡斗篷，项戴五彩长命锁与通灵宝玉，兴高采烈地用铜碾研磨胭脂。见你进门，他喜不自胜地丢下石臼迎了上来：\n*「哎呀！你可算来了，快同我坐下说说外头的新鲜事！」*"
			choices = []string{
				"笑着同宝玉见礼，坐下来同他品尝袭人端上的【枫露茶】",
				"好奇地打量宝玉项上那块天下闻名的‘通灵宝玉’",
				"劝宝玉仔细老爷待会儿查问功课，莫只顾弄胭脂",
				"动身前往【蘅芜苑】探望宝钗",
			}
			stateUp = &StateUpdate{Location: "怡红院"}
		case "蘅芜苑":
			narrative = "*你穿过大假山的插天翠嶂，步入蘅芜苑内。*\n\n一股极清冽淡雅的异草冷香幽幽袭来。屋室之内宛若雪洞一般素净无饰，案上只供着一个土定瓶，插着数枝异草。薛宝钗端坐案前引线刺绣，举止从容安详，抬起那张眼似水杏的面容，莞尔一笑。"
			choices = []string{
				"赞许蘅芜苑朴素清雅，向宝姐姐请教处世学问",
				"向宝钗打听薛家秘药【冷香丸】的制法与功效",
				"安静坐在一旁，看宝姑娘飞针走线刺绣花样",
				"告辞动身前往【沁芳亭与沁芳闸】",
			}
			stateUp = &StateUpdate{Location: "蘅芜苑"}
		case "大观园正门与曲径通幽":
			narrative = "*你来到大观园的朱红正门前。*\n\n开门便迎面一座翠嶂假山遮掩，‘非胸中大有丘壑者，不能为此’。穿过羊肠曲径，两旁奇花异草，树木葱茏，正是‘曲径通幽处，禅房花木深’。由此往前，可分道通向怡红院、潇湘馆各处胜景，亦可通往太虚幻境或折返荣府内堂。"
			choices = []string{
				"穿过曲径通幽，前往【潇湘馆】寻林妹妹",
				"沿着花木石径，前往【怡红院】寻宝玉",
				"漫步前往水声潺潺的【沁芳亭闸与滴翠亭】",
				"出园折返【荣国府荣禧堂与东院议事厅】",
				"心神凝定，冥想感应踏入【太虚幻境·薄命司石牌坊】",
			}
			stateUp = &StateUpdate{Location: "大观园正门与曲径通幽"}
		case "沁芳亭闸与滴翠亭", "沁芳亭与沁芳闸":
			narrative = "*你漫步来到大观园水脉枢纽的沁芳亭闸与滴翠亭。*\n\n朱栏环抱，清流自石罅中倾泻而下，两岸垂柳依依，桃花与梨花瓣随风纷扬，漂逐流水。‘花谢花飞花满天，红消香断有谁怜’，桥东山坳的花树下，依稀留着一抔净土筑成的小小落花冢。滴翠亭四面开敞，微风习习，正宜纳凉观景。"
			choices = []string{
				"驻足亭边凭栏观水，欣赏两岸落花流水的春色",
				"向亭边侍女采买一盒【薛家冷香丸】或【枫露茶】补给",
				"前往桥东山坳的落花冢，追寻黛玉收红埋香的诗意",
				"动身前往【栊翠庵】拜谒品茶",
			}
			stateUp = &StateUpdate{Location: "沁芳亭闸与滴翠亭"}
		case "荣国府荣禧堂与东院议事厅", "荣国府荣禧堂与账房":
			narrative = "*你穿出大观园正门，步入巍峨庄严的荣国府荣禧堂。*\n\n楠木正梁，大紫檀雕螭案，两边设着整齐的交椅。西侧跨院账房内，当家少奶奶王熙凤正扶着金钗核验各府对牌月钱，丹唇含笑，眼神如电，满堂婆子肃立不敢高声。"
			choices = []string{
				"上前向凤姐见礼，说明来意打探贾府近况",
				"前往荣府账房银号，办理白银存入或取现",
				"向平儿姑娘购置人参养荣丸等贵重贡品",
				"转身返回【大观园正门与曲径通幽】",
			}
			stateUp = &StateUpdate{Location: "荣国府荣禧堂与东院议事厅"}
		case "太虚幻境·薄命司石牌坊", "太虚幻境·薄命司":
			narrative = "*你周身忽感一阵轻灵飘忽，眼前白雾翻涌，竟踏上了一片无边无际的云霄仙境！*\n\n白玉石牌坊巍峨入云，‘假作真时真亦假，无为有处有还无’十四个大字神光流转。殿宇崇丽，【薄命司】内红檀木架陈列着金陵十二钗正册图谶。兼美仙姑（秦可卿）广袖流云，回眸微睇，唇角含着洞悉宿命的轻浅笑意。"
			choices = []string{
				"上前向兼美仙姑行礼，请教金陵十二钗图谶之玄奥",
				"走到薄命司木架前，翻阅林黛玉与宝钗的宿命判词",
				"探问可有挽救群芳落红、逆转还泪厄运之法",
				"转身穿过云雾，返回人间的【大观园正门与曲径通幽】",
			}
			stateUp = &StateUpdate{Location: "太虚幻境·薄命司石牌坊"}
		case "太虚幻境·遣香洞与孽海迷津":
			narrative = "*你随引路彩云步入遣香洞深处。*\n\n满室异香清绝，案上供着‘千红一窟’仙茗与‘万艳同杯’仙酿。殿后黑水翻滚、巨浪击天，深不见底的迷津横亘天地之间，远方隐隐传来哀怨动人的《红楼梦十二支曲》。"
			choices = []string{
				"请饮一盏‘千红一窟’仙茶，凝神参悟风月因果",
				"品尝一钟‘万艳同杯’仙酿，体会悲喜同尘之感",
				"远眺迷津惊涛，思索破迷归正之道",
				"退回【太虚幻境·薄命司石牌坊】",
			}
			stateUp = &StateUpdate{Location: "太虚幻境·遣香洞与孽海迷津"}
		case "神京金陵官道与薛记皇商总号":
			narrative = "*你步出贾府大门，来到繁华鼎沸的神京御街。*\n\n车马络绎，商铺林立。街西高耸着薛家的【薛记皇商通汇总号】，门悬金字招牌。正巧一乘雕花翠盖马车停在号前，北静王水溶身着亲王常服，面如冠玉，正由王府侍卫簇拥着含笑向你看来。"
			choices = []string{
				"上前向北静王见礼，攀谈结交并打探朝局风向",
				"步入薛记总号大堂，办理汇通票号银两存取",
				"向薛记掌柜选购御赐鹡鸰香念珠等名贵重宝",
				"动身折返【荣国府荣禧堂与东院议事厅】",
			}
			stateUp = &StateUpdate{Location: "神京金陵官道与薛记皇商总号"}
		case "秋爽斋":
			narrative = "*你步入大观园中路西侧的秋爽斋。*\n\n三间大敞厅并不隔断，轩昂阔朗，窗外蕉阴如泼，青翠欲滴。大理石案上摆放着斗大汝窑花囊与白菊，各朝法帖名琴陈设俨然。三姑娘贾探春正手握狼毫悬腕临帖，俊眼修眉，顾盼神飞，文彩精华逼人。"
			choices = []string{
				"上前向探春姑娘施礼，赞赏秋爽斋的轩昂阔大气象",
				"向探春探听海棠诗社的诗社雅集与题咏规约",
				"同探春探讨大观园水木花利承包之兴利良方",
				"漫步前往【大观楼与顾恩思义正殿】登高",
			}
			stateUp = &StateUpdate{Location: "秋爽斋"}
		case "大观楼与顾恩思义正殿":
			narrative = "*你拾级登上崇楼高阁【大观楼】。*\n\n正殿面阔七间，黄琉璃瓦，金碧辉煌，乃元妃省亲行幸驻跸之所。两联‘天地启宏慈，赤子苍生同感戴；古今垂旷典，九州万国被恩荣’。凭栏俯瞰，百亩园林湖山胜景尽入眼底，皇家行宫气派扑面而来。"
			choices = []string{
				"凭栏远眺全园，细察潇湘馆、蘅芜苑与沁芳水脉布局",
				"瞻仰正殿御赐金联与大典香炉，体会天家富贵之森严",
				"沿雕栏石阶走下，动身前往【沁芳亭闸与滴翠亭】",
			}
			stateUp = &StateUpdate{Location: "大观楼与顾恩思义正殿"}
		case "凹晶溪馆与芍药裀":
			narrative = "*你顺着假山曲径行至临水低凹处。*\n\n一汪碧水清澈见底，正是当年中秋联诗‘寒塘渡鹤影，冷月葬花魂’之所在。溪畔假山下的青石凳周围，满地落红缤纷，史湘云斜倚花石，身着男装小箭袖，手中微摇金扇，正笑意融融地向你招手。"
			choices = []string{
				"走到芍药石凳前同湘云见礼，品味落红花雨的清旷诗意",
				"向湘云探听芦雪庵割腥烤鹿肉联句的逸趣",
				"坐在凹晶临水窗槅前，轻吟‘冷月葬花魂’遥寄幽思",
				"动身前往西北高处的【栊翠庵】品茶",
			}
			stateUp = &StateUpdate{Location: "凹晶溪馆与芍药裀"}
		case "芦雪庵与暖香坞":
			narrative = "*你来到傍水依山的茅舍【芦雪庵】。*\n\n四面竹篱掩映，芦花摇曳如积雪初凝。屋内生着暖烘烘的地炉炭火，依稀留着烤鹿肉与大碗畅饮的焦香。隔壁暖香坞内，惜春正调和丹青朱砂，案头长卷正缓缓铺开大观园山水全景。"
			choices = []string{
				"围坐在地炉旁，烘烤双手驱散庭院寒露",
				"细观惜春笔下的大观园全景山水画卷进度",
				"动身前往【稻香村】感受田园风物",
				"穿过竹径返回【潇湘馆】探望黛玉",
			}
			stateUp = &StateUpdate{Location: "芦雪庵与暖香坞"}
		case "稻香村":
			narrative = "*你穿过竹篱柴扉，步入黄泥矮墙的【稻香村】。*\n\n青旗挑出杏帘在望，门外桑柘榆柳杂树成荫，菜畦水井一应俱全。在繁华锦绣的大观园中，此处宛如一处朴拙安详的桃源古庄，清风徐来，稻麦草香怡人。"
			choices = []string{
				"漫步于田园菜畦之间，深吸一口质朴的泥土清香",
				"在柴扉青旗下小憩，品味隐逸农家的宁静恬淡",
				"动身前往相连的【蘅芜苑】探望宝姑娘",
			}
			stateUp = &StateUpdate{Location: "稻香村"}
		case "宁国府贾氏宗祠与天香楼":
			narrative = "*你迈入威严森整的宁国府。*\n\n贾氏宗祠门枕一对高大汉白玉石狮，殿堂内‘勋业有光’匾额肃穆，供奉着列祖神牌与帝王御赐铁券。后院会芳园中高耸天香楼，重檐画栋，在金陵黄昏的晚霞中透出一抹盛极转衰的幽微与苍凉。"
			choices = []string{
				"在宗祠门前驻足瞻仰，感念宁荣二公开创世家的百年功业",
				"向宁府管事打听会芳园与天香楼昔日宴乐盛况",
				"动身前往【神京金陵官道与薛记皇商总号】",
				"折返【荣国府荣禧堂与东院议事厅】",
			}
			stateUp = &StateUpdate{Location: "宁国府贾氏宗祠与天香楼"}
		case "栊翠庵":
			narrative = "*你沿着盘陀石径拾级而上，来到大观园西北高处的栊翠庵。*\n\n数十株老红梅在风中摇曳，宛若胭脂燃雪。庵门虚掩，清磬冷香。缁衣素面的妙玉正用锡铫烹煮梅花雪水，眸光清冷如冰，冷冷向门外望来。"
			choices = []string{
				"双手合十恭敬致意，向妙玉请益烹雪点茶之法",
				"赞赏庵外红梅傲雪凌霜的幽绝气象",
				"静坐门外石阶，品味空山古刹的幽深禅韵",
				"告辞返回【沁芳亭与沁芳闸】",
			}
			stateUp = &StateUpdate{Location: "栊翠庵"}
		default:
			narrative = fmt.Sprintf("*你踏入了【%s】。*\n\n周围的环境与光线随之改变，空气中弥漫着不同寻常的氛围。你警惕地环视四周，等待着下一步的探索。", moveTo)
			choices = []string{"仔细侦查周围的可疑动静", "寻找有价值的线索或物品", "返回之前的区域"}
			stateUp = &StateUpdate{Location: moveTo}
		}
	} else if strings.Contains(newAction, "麦格") || targetNPC == "麦格老板" {
		narrative = "*你快步走到宽厚的橡木吧台前。*\n\n满脸络腮胡的老板**麦格**将一大杯顶着白花花麦芽沫的滚烫麦酒「砰」地顿在吧台上，热气蒸腾而起。\n\n*「哈哈！新来的朋友，听你刚才的语气，似乎对这阵子地底下的动静很上心？」*\n麦格压低了声音，身子向前倾了倾，眼中闪过老猎人的机敏：\n*「实不相瞒，三天前有矿工在地窖后的老坑道里撞见了大片幽蓝冰晶，还听到了锁链的震颤！城里的领主已经开出了八十枚金币的悬赏，但至今没人敢去底层探个究竟。你要是真打算去碰碰运气，最好先把抗寒药膏和火把备足了！」*"
		choices = []string{
			"付 5 枚金币买下这杯麦酒，向麦格追问矿坑底部的地图细节",
			"询问麦格这间酒馆里其他客人（艾莉亚、幽灵）的底细",
			"表示自己愿意接下领主的悬赏，询问有没有顺手的探险装备可买",
			"端着麦酒转身走向壁炉旁的艾莉亚",
		}
		stateUp = &StateUpdate{
			GoldDelta: -2,
			ItemAdd:   "热麦酒 x1",
			NPCDelta: &NPCDelta{
				NPCName:        "麦格老板",
				AffectionDelta: 4,
				TrustDelta:     3,
				Mood:           "豪爽热情",
			},
		}
	} else if strings.Contains(newAction, "艾莉亚") || targetNPC == "艾莉亚·逐星者" {
		narrative = "*你放轻脚步，走近壁炉旁那张铺着厚绒毯的独立扶手椅。*\n\n银发法师**艾莉亚**轻轻合上手中那卷绘满星轨与魔力流向的羊皮古卷，冰蓝色的眼眸冷淡地向你扫来。法袍周围隐约泛着一丝寒霜微光。\n\n*「凡人，你身上带着一股浓烈的地脉以太辐射……你刚才去过地窖入口了？」*\n少女法师微微挑起细眉，指尖凝结出一团旋转的冰晶符文，声音清冷而严谨：\n*「那座矮人矿坑可不是给普通冒险者寻欢作乐的地方。七百年前，星辰尖塔的先贤在那里封印了狂暴的以太结晶核。如果你执意要去寻死，至少把这枚【以太稳定符文石】带上，别让紊乱的魔力把整座酒馆都炸平了。」*"
		choices = []string{
			"恭敬地向艾莉亚致谢，并收下【以太稳定符文石】",
			"向艾莉亚询问古代封印的具体弱点与修复咒文",
			"邀请高傲的大魔导师一同前往地底矿坑展开调查",
			"委婉地告辞，走向角落里的黑衣特工幽灵",
		}
		stateUp = &StateUpdate{
			ItemAdd: "以太稳定符文石 x1",
			NPCDelta: &NPCDelta{
				NPCName:        "艾莉亚·逐星者",
				AffectionDelta: 5,
				TrustDelta:     3,
				Mood:           "微显认可",
			},
		}
	} else if strings.Contains(newAction, "幽灵") || targetNPC == "幽灵" {
		narrative = "*你径直走向酒馆最阴暗的角落卡座。*\n\n身披黑色战术风衣的独行猎人**幽灵**并未抬头，手指却已搭在隐蔽手弩的扳机上。微光从他兜帽边缘漏出，映照出一只泛着冷蓝色幽芒的军规级机械义眼。\n\n*「站住。在三步外停下。」*\n幽灵的声音低沉干练，透过骨传导透出冰冷的威压：\n*「你身上有魔力晶石的摩擦味，还有老麦格酒桶的霉气。地底下的悬赏我也看了，但领主府的卫兵早已在小镇外设了卡。你想吃下这块蛋糕，凭你手里的铁剑恐怕连矿坑外围的晶化石魔都破不开防。要合作吗？情报五五开，矿石归我，悬赏金币归你。」*"
		choices = []string{
			"同意与幽灵达成合作协议，询问他掌握的情报与侦察手段",
			"拒绝合作，但提出用手里的干粮或金币向他交换情报",
			"警惕地后撤，回到大堂中央",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "幽灵 (Ghost)",
				FearDelta:      2,
				TrustDelta:     4,
				ObedienceDelta: 1,
				Mood:           "冷冽戒备",
			},
		}
	} else if strings.Contains(newAction, "黛玉") || targetNPC == "林黛玉" {
		narrative = "*你缓步走到潇湘馆案前。*\n\n**林黛玉**素手持卷，那一双含情目微抬，眸光灵秀却透着几分孤傲与娇弱。见你言辞诚恳、步履轻缓未带市井浊气，她轻蹙的罥烟眉微舒，绢帕掩唇低咳了一声：\n*「……你倒是个懂礼的。这大观园里人人忙着逢迎富贵，难得有人静下心来听这千竿修竹的冷露风声。坐罢，紫鹃，把咱们新收的梅花清茶奉上一盏。」*"
		choices = []string{
			"向黛玉请教案头《王摩诘集》中的诗境意趣",
			"拿出随身携带的【苏式松子糖】，温言劝黛玉吃药后甜甜嘴",
			"询问黛玉咳嗽之症，提议为她去薛家求取一剂【冷香丸】",
			"轻声告辞，不忍久扰林妹妹静养",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "林黛玉",
				AffectionDelta: 6,
				TrustDelta:     4,
				Mood:           "意兴微展",
			},
		}
	} else if strings.Contains(newAction, "宝钗") || targetNPC == "薛宝钗" {
		narrative = "*你迈步走近蘅芜苑的素木几案。*\n\n**薛宝钗**停下手中的针线，端肃温雅的面容上浮起一抹和煦沉稳的笑意。异草冷香微泛，她轻理云鬓，语调平缓通达：\n*「世兄（世姐）快请坐。方才我还同母亲念叨，如今外头风头正紧，贾府虽烈火烹油，却更需谨慎守拙。阁下行止沉着有度，不知今日前来，是为切磋书画，还是因庭院琐事而来？」*"
		choices = []string{
			"赞赏宝钗端庄持重、大智若愚的大家风范",
			"向宝姑娘求购一丸薛家秘制【冷香丸】以备防身安神",
			"探讨当下世道立身处世之道，请教守拙自持的智慧",
			"起身施礼告辞，动身前往怡红院探访宝玉",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "薛宝钗",
				AffectionDelta: 4,
				TrustDelta:     5,
				Mood:           "温雅和煦",
			},
		}
	} else if strings.Contains(newAction, "宝玉") || targetNPC == "贾宝玉" {
		narrative = "*你快步跨进怡红院暖阁。*\n\n**贾宝玉**一见你来，登时眼角眉梢皆是欢喜，手里的胭脂石臼啪地一放，拉着你的衣袖连声笑道：\n*「好哥哥（好姐姐）！快来看我研磨的玉簪花胭脂，红艳得跟凝脂一般！袭人方才还劝我读书，直把人愁杀。快坐下，陪我尝尝昨儿收的枫露茶，再同我讲讲外头的奇闻异事！」*"
		choices = []string{
			"同宝玉一道赏鉴刚磨好的胭脂香膏，笑谈逸趣",
			"接过袭人奉上的【枫露茶】，向宝玉打探‘通灵宝玉’的来历",
			"好心提醒宝玉提防贾老爷问责，不可太过荒废时文",
			"告辞前往【潇湘馆】看看林妹妹今日精神如何",
		}
		stateUp = &StateUpdate{
			ItemAdd: "怡红院枫露茶 x1",
			NPCDelta: &NPCDelta{
				NPCName:        "贾宝玉",
				AffectionDelta: 7,
				TrustDelta:     5,
				Mood:           "喜笑颜开",
			},
		}
	} else if strings.Contains(newAction, "凤姐") || strings.Contains(newAction, "王熙凤") || targetNPC == "王熙凤" {
		narrative = "*你踏入荣禧堂西暖阁。*\n\n**王熙凤**正扶着发髻上的朝阳五凤挂珠钗，手里一串对牌敲得桌案笃笃作响。一见你进门，她丹凤三角眼一挑，丹唇微启，爽朗响亮的笑声登时响彻内堂：\n*「哟！我说今早喜鹊在廊檐叫个不停，原是有贵客登门！来来，快奉好茶！咱们明人不说暗话，今日来我凤辣子这儿，是公账有差使，还是手头紧想支几两现银周转？」*"
		choices = []string{
			"夸赞凤奶奶治家如神、阖府上下治理得井井有条",
			"向凤姐打听荣府近期收支银库与管事采办的差使",
			"请凤姐开具对牌，去荣府账房支领/存放白银",
			"告退离开荣禧堂，返回大观园漫游",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "王熙凤",
				AffectionDelta: 4,
				TrustDelta:     4,
				Mood:           "精明赞许",
			},
		}
	} else if strings.Contains(newAction, "妙玉") || targetNPC == "妙玉" {
		narrative = "*你轻扣栊翠庵虚掩的木扉。*\n\n数十株老红梅暗香袭人。**妙玉**身披缁衣，素手轻持茶筅，用五年前埋于梅花树下的残雪徐徐烹茶。她眸光清冷孤傲，打量了你两眼，语调不带一丝人间烟火气：\n*「……既然来了，便净手入内罢。我这儿无山珍海味，唯有一盏梅雪清茗。若懂茶道禅心，便可与贫尼同饮一巡；若只是贪慕虚名，趁早归去罢。」*"
		choices = []string{
			"端坐几前净手捧杯，细细品味‘老君眉’烹雪之妙",
			"同妙玉论及《庄子》与佛门般若清净之义",
			"赞赏庵外红梅孤标傲雪的出尘意境",
			"双手合十恭谨告辞，漫步返回沁芳亭",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "妙玉",
				AffectionDelta: 5,
				TrustDelta:     4,
				Mood:           "幽寂清平",
			},
		}
	} else if strings.Contains(newAction, "湘云") || strings.Contains(newAction, "史湘云") || targetNPC == "史湘云" {
		narrative = "*你走近落英缤纷的芍药假山石凳。*\n\n**史湘云**一身英挺的海棠红箭袖长袍，鬓边斜插着一朵盛放的粉芍药。她将手中的金折扇往石案上一敲，眉飞色舞，声若银铃：\n*「哈哈！快来快来！我正嫌这园子里姐姐妹妹们太斯文，‘是真名士自风流’，待会儿咱们去芦雪庵生起地炉，大碗喝热酒，割腥啖膻烤大鹿肉去！敢不敢同我比划比划联句行酒令？」*"
		choices = []string{
			"豪爽应允湘云的烤鹿肉诗社之约，同她谈笑碰杯",
			"打趣湘云‘爱哥哥’的娇憨口音与名士豪放派头",
			"将落满青石凳的落英芍药轻扫干净，温言劝她莫要着凉",
			"告辞动身前往【秋爽斋】寻探春商议诗社",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "史湘云",
				AffectionDelta: 6,
				TrustDelta:     5,
				Mood:           "豪迈畅怀",
			},
		}
	} else if strings.Contains(newAction, "探春") || strings.Contains(newAction, "贾探春") || targetNPC == "贾探春" {
		narrative = "*你步入轩昂阔朗的秋爽斋。*\n\n**贾探春**正悬腕提笔临摹颜鲁公法帖，一见你进来，将狼毫搁在玉笔架上，俊眼修眉间透出掩不住的精明端方与英迈气魄：\n*「快请坐。方才我还同待书说，这园子虽大，若只知挥霍不知生计，日后必成大蠹！我正拟定大观园花木水塘分派老妈妈们承包的章程。阁下向来见多识广，且帮我参详参详，这开源节流的法子可行得通？」*"
		choices = []string{
			"大力赞赏探春兴利除弊的大智慧，提出承包节流的锦囊妙计",
			"与探春研讨海棠诗社的秋社诗律与笺纸题咏",
			"赠送探春一份上好【宣德炉百炼香】，以助笔墨清韵",
			"告辞前往【大观楼与顾恩思义正殿】巡视行宫",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "贾探春",
				AffectionDelta: 5,
				TrustDelta:     6,
				Mood:           "振奋赞许",
			},
		}
	} else if strings.Contains(newAction, "秦可卿") || strings.Contains(newAction, "兼美") || strings.Contains(newAction, "警幻") || targetNPC == "秦可卿·兼美仙姑" || targetNPC == "秦可卿" {
		narrative = "*你仰首望向太虚幻境石牌坊下的绰约仙姿。*\n\n**秦可卿（兼美仙姑）**广袖轻舒，仙云缭绕。其鲜艳妩媚有似宝钗，风流袅娜则如黛玉，美兼二人而超尘出世。她启朱唇，发皓齿，声如空谷佩玉：\n*「茫茫大士渺渺真人曾言：‘因空见色，由色生情，传情入色，自色悟空’。金陵十二钗风流孽债，皆系于此薄命司中。阁下既入此玄境，可知这繁华三千，终究是一场红楼幽梦？若要求取解脱，当思盛筵必散之警。」*"
		choices = []string{
			"躬身受教，向兼美仙姑请益破除红尘情执执妄的至理",
			"询问薄命司十二钗图谶判词中可有避凶趋吉的转机",
			"恳请仙姑赐下一滴迷津还魂甘露以佑红楼群芳",
			"辞别仙姑，穿过牌坊返回凡间【神京金陵官道与薛记皇商总号】",
		}
		stateUp = &StateUpdate{
			NPCDelta: &NPCDelta{
				NPCName:        "秦可卿·兼美仙姑",
				AffectionDelta: 6,
				TrustDelta:     6,
				Mood:           "玄妙超脱",
			},
		}
	} else if strings.Contains(newAction, "北静王") || strings.Contains(newAction, "水溶") || targetNPC == "北静王水溶" || targetNPC == "北静王 (水溶)" {
		narrative = "*你快步走到神京官道薛记总号前的雕花马车旁。*\n\n**北静王水溶**头戴鹡鸰香玉冠，面如美玉，目若朗星。他温润含笑，自车内微一欠身，侍从捧出一串异香扑鼻的念珠：\n*「名花倾国，四海同春。本王路经薛记总号，不想偶遇仁兄（姑娘）。荣宁二府世交深厚，贤公之风犹在眼前。今日结缘，这串圣上亲赐的【鹡鸰香念珠】且赠与君，日后若有难处，北静王府大门常开。」*"
		choices = []string{
			"恭敬接下【御赐鹡鸰香念珠】，深表对千岁知遇之恩的谢意",
			"向北静王探问朝廷对江南织造与贾薛两家的态度与风向",
			"陪同千岁移步薛记总号内堂清谈朝野典故",
			"施礼别过王爷，前往荣国府东院向凤姐回话",
		}
		stateUp = &StateUpdate{
			ItemAdd: "御赐鹡鸰香念珠 x1",
			NPCDelta: &NPCDelta{
				NPCName:        "北静王水溶",
				AffectionDelta: 7,
				TrustDelta:     6,
				Mood:           "谦和礼贤",
			},
		}
	} else {
		isHonglou := world != nil && (world.ID == "world_dream_red_mansions" || strings.Contains(world.Title, "红楼") || strings.Contains(world.Description, "大观园"))
		if isHonglou {
			responses := []struct {
				text    string
				choices []string
			}{
				{
					text: fmt.Sprintf("*你在大观园与红楼世家之间从容前行：【%s】。*\n\n周围假山叠翠，花木扶疏，清澈的沁芳溪水环绕石桥蜿蜒流淌。远处依稀传来丫鬟婆子们的笑语声与深宅大院的琴音，空气中浮动着淡淡的杜衡与幽竹清气。", newAction),
					choices: []string{
						"漫步前往【潇湘馆】探看林黛玉与幽竹",
						"前往【蘅芜苑】拜访端庄守拙的宝姑娘",
						"前往【怡红院】寻贾宝玉品茗清谈",
						"出园前往【荣国府荣禧堂与东院议事厅】向凤姐打探账房管事",
					},
				},
				{
					text: fmt.Sprintf("*你的举动【%s】在锦绣红楼的画卷中荡开一丝涟漪。*\n\n穿林拂花，游廊画栋。大观园的景致随着日色更迭变幻，不论是太虚幻境的幽邃玄奥，还是凡尘公府的富贵繁华，皆在此刻静默交织。", newAction),
					choices: []string{
						"前往【秋爽斋】拜访阔朗英迈的探春姑娘",
						"前往【凹晶溪馆与芍药裀】寻湘云烤肉联句",
						"前往【太虚幻境·薄命司石牌坊】翻阅群芳宿命簿",
						"前往【神京金陵官道与薛记皇商总号】巡视商号票号",
					},
				},
			}
			picked := responses[rand.Intn(len(responses))]
			narrative = picked.text
			choices = picked.choices
		} else {
			responses := []struct {
				text    string
				choices []string
			}{
				{
					text: fmt.Sprintf("*世界意志回应了你的举动：【%s】。*\n\n你环顾四周，敏锐地察觉到空气中魔力流动的微弱异样。酒馆壁炉的火焰在某一瞬间骤然跳动为冰蓝色，酒客们的喧哗声稍稍停滞，随后又恢复了日常。麦格老板望了你一眼，而艾莉亚若有所思地望向窗外狂暴的暴风雪。", newAction),
					choices: []string{
						"前往吧台向麦格老板询问刚才的火焰异象",
						"前往壁炉旁向银发法师艾莉亚请教魔力波动",
						"离开大堂，动身前往【酒馆地窖密道】进行调查",
						"推门走出酒馆，到【风雪小镇广场】透透气",
					},
				},
				{
					text: fmt.Sprintf("*你执行了行动：%s。*\n\n你的动作引来了大堂内几位老练冒险者的注意。你清晰地感到自己的心跳在寒夜中沉稳跳动，行囊中的武器随时可以出鞘。周围的世界正随着你的选择而悄然演变。", newAction),
					choices: []string{
						"与身旁的冒险者搭话交换情报",
						"走向地窖密道入口调查地下震动",
						"在壁炉旁坐下恢复体能",
					},
				},
			}
			picked := responses[rand.Intn(len(responses))]
			narrative = picked.text
			choices = picked.choices
		}
	}

	runes := []rune(narrative)
	chunkSize := 4
	for i := 0; i < len(runes); i += chunkSize {
		select {
		case <-ctx.Done():
			return
		default:
		}
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunk := string(runes[i:end])
		eventChan <- WorldStreamEvent{
			Type:    "delta",
			Content: chunk,
		}
		time.Sleep(20 * time.Millisecond)
	}

	eventChan <- WorldStreamEvent{
		Type:        "done",
		Content:     narrative,
		Choices:     choices,
		StateUpdate: stateUp,
	}
}

// ================= Models Query API =================

// FetchAvailableModels queries OpenAI-compatible /v1/models (or /models or Ollama /api/tags)
func (s *LLMService) FetchAvailableModels(ctx context.Context, baseURL, apiKey string) ([]string, error) {
	baseURL = strings.TrimSpace(baseURL)
	baseURL = strings.TrimRight(baseURL, "/")

	var urls []string
	if strings.HasSuffix(baseURL, "/v1") || strings.Contains(baseURL, "/v1/") {
		urls = append(urls, baseURL+"/models")
		urls = append(urls, strings.TrimSuffix(baseURL, "/v1")+"/api/tags")
	} else {
		urls = append(urls, baseURL+"/v1/models")
		urls = append(urls, baseURL+"/models")
		urls = append(urls, baseURL+"/api/tags") // Ollama native
	}

	var lastErr error
	for _, targetURL := range urls {
		req, err := http.NewRequestWithContext(ctx, "GET", targetURL, nil)
		if err != nil {
			lastErr = err
			continue
		}
		if apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}

		resp, err := s.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized {
			resp.Body.Close()
			return nil, fmt.Errorf("认证失败 (HTTP 401): 请检查 API Key 是否正确")
		}
		if resp.StatusCode == http.StatusForbidden {
			resp.Body.Close()
			return nil, fmt.Errorf("访问被拒绝 (HTTP 403): 请检查 API Key 权限")
		}
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			lastErr = fmt.Errorf("接口返回 HTTP %d: %s", resp.StatusCode, string(body))
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		models := parseModelsJSON(body)
		if len(models) > 0 {
			sort.Strings(models)
			return models, nil
		}
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("未能从指定服务接口解析出可用模型列表")
}

func parseModelsJSON(data []byte) []string {
	var generic struct {
		Data   []json.RawMessage `json:"data"`
		Models []json.RawMessage `json:"models"`
	}
	_ = json.Unmarshal(data, &generic)

	items := append(generic.Data, generic.Models...)
	if len(items) == 0 {
		var arr []json.RawMessage
		if err := json.Unmarshal(data, &arr); err == nil {
			items = arr
		}
	}

	seen := make(map[string]bool)
	var result []string

	extractID := func(raw json.RawMessage) string {
		var str string
		if err := json.Unmarshal(raw, &str); err == nil && str != "" {
			return str
		}
		var obj struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Model string `json:"model"`
		}
		if err := json.Unmarshal(raw, &obj); err == nil {
			if obj.ID != "" {
				return obj.ID
			}
			if obj.Name != "" {
				return obj.Name
			}
			if obj.Model != "" {
				return obj.Model
			}
		}
		return ""
	}

	for _, it := range items {
		id := strings.TrimSpace(extractID(it))
		if id != "" && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}

	return result
}
