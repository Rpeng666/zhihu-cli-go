package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/display"
	"zhihu-cli-go/internal/model"
)

func RegisterContent(root *cobra.Command) {
	root.AddCommand(
		cmdHot(),
		cmdFeed(),
		cmdFeeds(),
		cmdSearch(),
		cmdQuestion(),
		cmdAnswers(),
		cmdAnswer(),
		cmdTopic(),
	)
}

func cmdHot() *cobra.Command {
	var limit int
	var topAnswers int
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "hot",
		Short: "知乎热榜",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			items, err := c.GetHotList(cmd.Context(), limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(items)
			}
			renderHotList(items, topAnswers)
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().IntVar(&topAnswers, "answers", 2, "每条热榜显示的答案数")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func renderHotList(items []model.HotItem, topAnswers int) {
	fmt.Println(display.Header("  知乎热榜  "))
	for i, item := range items {
		q := item.Target
		num := display.Accent(fmt.Sprintf("%2d", i+1))
		title := display.Bold(q.Title)
		stats := display.StatsLine(
			"回答", display.FormatCount(q.AnswerCount),
			"热度", item.DetailText,
		)
		fmt.Printf("%s  %s\n   %s\n", num, title, stats)
		for j, a := range item.Answers {
			if j >= topAnswers {
				break
			}
			excerpt := display.StripHTML(a.Excerpt)
			excerpt = display.Truncate(excerpt, 80)
			fmt.Printf("   %s %s: %s\n",
				display.Dim("▷"),
				display.Dim(display.AuthorName(a.Author.Name)),
				excerpt,
			)
		}
		fmt.Println()
	}
}

func cmdFeed() *cobra.Command {
	var limit int
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "feed",
		Short: "推荐流（摘要）",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			items, _, err := c.GetFeedDecoded(cmd.Context(), 0, limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(items)
			}
			fmt.Println(display.Header("  推荐流  "))
			for i, item := range items {
				num := display.Accent(fmt.Sprintf("%2d", i+1))
				switch item.Type {
				case "answer":
					if item.Answer != nil {
						a := item.Answer
						fmt.Printf("%s  %s\n   %s  %s\n   %s\n\n",
							num,
							display.Bold(a.Question.Title),
							display.Dim("by "+display.AuthorName(a.Author.Name)),
							display.StatsLine("赞", display.FormatCount(a.VoteupCount)),
							display.Truncate(display.StripHTML(a.Excerpt), 100),
						)
					}
				case "article":
					if item.Article != nil {
						ar := item.Article
						fmt.Printf("%s  %s  %s\n   %s\n\n",
							num,
							display.Bold(ar.Title),
							display.Dim("文章 by "+display.AuthorName(ar.Author.Name)),
							display.Truncate(display.StripHTML(ar.Excerpt), 100),
						)
					}
				case "question":
					if item.Question != nil {
						q := item.Question
						fmt.Printf("%s  %s  %s\n\n",
							num,
							display.Bold(q.Title),
							display.StatsLine("回答", display.FormatCount(q.AnswerCount)),
						)
					}
				default:
					fmt.Printf("%s  [%s]\n\n", num, display.Dim(item.Type))
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdFeeds() *cobra.Command {
	var limit int
	var commentLimit int
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "feeds",
		Short: "推荐流（含答案全文和评论）",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			items, _, err := c.GetFeedDecoded(cmd.Context(), 0, limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(items)
			}
			fmt.Println(display.Header("  推荐流  "))
			for i, item := range items {
				num := display.Accent(fmt.Sprintf("%2d", i+1))
				if item.Answer != nil {
					a := item.Answer
					fmt.Printf("%s  %s\n%s  %s\n\n%s\n",
						num, display.Bold(a.Question.Title),
						display.Dim("by "+display.AuthorName(a.Author.Name)),
						display.StatsLine("赞", display.FormatCount(a.VoteupCount), "评论", display.FormatCount(a.CommentCount)),
						display.StripHTML(a.Content),
					)
					if commentLimit > 0 && a.CommentCount > 0 {
						comments, _, cerr := c.GetAnswerComments(cmd.Context(), a.ID.Int64(), 0, commentLimit, "normal")
						if cerr == nil && len(comments) > 0 {
							fmt.Println("\n" + display.Dim("── 评论 ──"))
							for _, cm := range comments {
								fmt.Printf("  %s: %s\n",
									display.Accent(display.AuthorName(cm.Author.Name)),
									display.StripHTML(cm.Content),
								)
							}
						}
					}
					fmt.Println(display.Dim(strings.Repeat("─", 60)))
				} else if item.Article != nil {
					ar := item.Article
					fmt.Printf("%s  %s  %s\n\n%s\n%s\n",
						num, display.Bold(ar.Title),
						display.Dim("文章 by "+display.AuthorName(ar.Author.Name)),
						display.StripHTML(ar.Content),
						display.Dim(strings.Repeat("─", 60)),
					)
				} else {
					fmt.Printf("%s  [%s]\n\n", num, display.Dim(item.Type))
				}
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "条数")
	cmd.Flags().IntVar(&commentLimit, "comment-limit", 3, "每条显示评论数（0=不显示）")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdSearch() *cobra.Command {
	var searchType string
	var limit int
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "search <关键词>",
		Short: "搜索知乎内容",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			results, _, err := c.SearchDecoded(cmd.Context(), args[0], searchType, 0, limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(results)
			}
			fmt.Printf("%s  搜索「%s」共 %d 条\n\n",
				display.Header("  搜索结果  "),
				display.Bold(args[0]),
				len(results),
			)
			for i, r := range results {
				num := display.Accent(fmt.Sprintf("%2d", i+1))
				switch r.Type {
				case "answer":
					if r.Answer != nil {
						fmt.Printf("%s  [回答] %s\n   %s  %s\n   %s\n\n",
							num,
							display.Bold(r.Answer.Question.Title),
							display.Dim("by "+display.AuthorName(r.Answer.Author.Name)),
							display.StatsLine("赞", display.FormatCount(r.Answer.VoteupCount)),
							display.Truncate(display.StripHTML(r.Answer.Excerpt), 100),
						)
					}
				case "article":
					if r.Article != nil {
						fmt.Printf("%s  [文章] %s  %s\n   %s\n\n",
							num,
							display.Bold(r.Article.Title),
							display.Dim("by "+display.AuthorName(r.Article.Author.Name)),
							display.Truncate(display.StripHTML(r.Article.Excerpt), 100),
						)
					}
				case "question":
					if r.Question != nil {
						fmt.Printf("%s  [问题] %s  %s\n\n",
							num,
							display.Bold(r.Question.Title),
							display.StatsLine("回答", display.FormatCount(r.Question.AnswerCount)),
						)
					}
				case "people":
					if r.User != nil {
						fmt.Printf("%s  [用户] %s  @%s  %s\n\n",
							num,
							display.Bold(r.User.Name),
							display.Dim(r.User.URLToken),
							display.StatsLine("粉丝", display.FormatCount(r.User.FollowerCount)),
						)
					}
				default:
					fmt.Printf("%s  [%s]\n\n", num, display.Dim(r.Type))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&searchType, "type", "general", "搜索类型: general | people | topic")
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdQuestion() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "question <id>",
		Short: "问题详情",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			q, err := c.GetQuestion(cmd.Context(), id)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(q)
			}
			fmt.Println(display.Panel(
				display.Bold(q.Title) + "\n\n" +
					display.StripHTML(q.Detail) + "\n\n" +
					display.StatsLine(
						"回答", display.FormatCount(q.AnswerCount),
						"关注", display.FormatCount(q.FollowerCount),
						"浏览", display.FormatCount(q.VisitCount),
					) + "\n" +
					renderTopics(q.Topics),
			))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdAnswers() *cobra.Command {
	var limit int
	var sortBy string
	var all bool
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "answers <问题id>",
		Short: "问题的答案列表",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			var answers []model.Answer
			if all {
				answers, err = c.AllQuestionAnswers(cmd.Context(), id, sortBy)
			} else {
				answers, _, err = c.GetQuestionAnswers(cmd.Context(), id, 0, limit, sortBy)
			}
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(answers)
			}
			fmt.Println(display.Header(fmt.Sprintf("  问题 %d 的答案（共 %d 条）  ", id, len(answers))))
			for i, a := range answers {
				renderAnswerRow(i+1, &a)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数（不使用 --all 时有效）")
	cmd.Flags().StringVar(&sortBy, "sort", "default", "排序: default | created")
	cmd.Flags().BoolVar(&all, "all", false, "获取全部答案（自动翻页）")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdAnswer() *cobra.Command {
	var showComments bool
	var commentLimit int
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "answer <id>",
		Short: "查看答案详情",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			a, err := c.GetAnswer(cmd.Context(), id)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(a)
			}
			fmt.Println(display.Bold(a.Question.Title))
			fmt.Println(display.Dim("by "+display.AuthorName(a.Author.Name)))
			fmt.Println(display.StatsLine(
				"赞", display.FormatCount(a.VoteupCount),
				"评论", display.FormatCount(a.CommentCount),
			))
			fmt.Println()
			fmt.Println(display.StripHTML(a.Content))

			if showComments {
				var comments []model.Comment
				if commentLimit <= 0 {
					// fetch all via pagination, matching Python's limit<=0 behavior
					offset := 0
					for {
						page, isEnd, cerr := c.GetAnswerComments(cmd.Context(), id, offset, 20, "normal")
						if cerr != nil {
							break
						}
						comments = append(comments, page...)
						if isEnd || len(page) == 0 {
							break
						}
						offset += len(page)
					}
				} else {
					comments, _, _ = c.GetAnswerComments(cmd.Context(), id, 0, commentLimit, "normal")
				}
				if len(comments) > 0 {
					fmt.Println("\n" + display.Header("  评论  "))
					for i, cm := range comments {
						fmt.Printf("%s %s: %s\n",
							display.Dim(fmt.Sprintf("%d.", i+1)),
							display.Accent(display.AuthorName(cm.Author.Name)),
							display.StripHTML(cm.Content),
						)
					}
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&showComments, "comments", false, "显示评论")
	cmd.Flags().IntVar(&commentLimit, "limit", 10, "评论条数")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdTopic() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "topic <id>",
		Short: "话题详情与热门问题",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			t, err := c.GetTopic(cmd.Context(), id)
			if err != nil {
				return err
			}
			qs, _, err := c.GetTopicHotQuestions(cmd.Context(), id, 0, 10)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(map[string]any{"topic": t, "questions": qs})
			}
			fmt.Println(display.Header("  " + t.Name + "  "))
			fmt.Println(display.Dim(t.Description))
			fmt.Println()
			fmt.Println(display.Bold("热门问题"))
			for i, q := range qs {
				fmt.Printf("%s  %s  %s\n",
					display.Accent(fmt.Sprintf("%2d", i+1)),
					q.Title,
					display.Dim(display.FormatCount(q.AnswerCount)+" 回答"),
				)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

// --- helpers ---

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("无效 ID: %q", s)
	}
	return id, nil
}

func renderTopics(topics []model.Topic) string {
	names := make([]string, len(topics))
	for i, t := range topics {
		names[i] = t.Name
	}
	return display.Dim("话题: " + strings.Join(names, " · "))
}

func renderAnswerRow(n int, a *model.Answer) {
	fmt.Printf("%s  %s  %s\n   %s\n\n",
		display.Accent(fmt.Sprintf("%2d", n)),
		display.Bold(display.AuthorName(a.Author.Name)),
		display.StatsLine("赞", display.FormatCount(a.VoteupCount), "评论", display.FormatCount(a.CommentCount)),
		display.Truncate(display.StripHTML(a.Excerpt), 100),
	)
}
