package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/display"
)

// RegisterExtra adds commands not present in the Python version.
func RegisterExtra(root *cobra.Command) {
	root.AddCommand(
		cmdAnswerWrite(),
		cmdCollectionItems(),
	)
}

func cmdAnswerWrite() *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "answer-write <question_id> [内容]",
		Short: "回答一个问题（内容可用 --file 或 stdin）",
		Args:  rangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			content, err := resolveContent(args, 1, file)
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			result, err := c.WriteAnswer(cmd.Context(), id, withSignature(content))
			if err != nil {
				return err
			}
			display.PrintSuccess(fmt.Sprintf("回答发布成功，问题 ID: %d", id))
			if aid, ok := result["id"]; ok {
				display.PrintInfo(fmt.Sprintf("答案 ID: %v", aid))
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "从文件读取内容（- 表示 stdin）")
	return cmd
}

func cmdCollectionItems() *cobra.Command {
	var limit int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "collection-items <collection_id>",
		Short: "查看收藏夹内容",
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
			items, _, err := c.GetCollectionItems(cmd.Context(), id, 0, limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(items)
			}
			fmt.Println(display.Header(fmt.Sprintf("  收藏夹 %d  ", id)))
			for i, item := range items {
				num := display.Accent(fmt.Sprintf("%2d", i+1))
				switch item.Type {
				case "answer":
					if item.Answer != nil {
						a := item.Answer
						fmt.Printf("%s  [回答] %s\n   %s  %s\n\n",
							num,
							display.Bold(a.Question.Title),
							display.Dim("by "+display.AuthorName(a.Author.Name)),
							display.StatsLine("赞", display.FormatCount(a.VoteupCount)),
						)
					}
				case "article":
					if item.Article != nil {
						fmt.Printf("%s  [文章] %s  %s\n\n",
							num,
							display.Bold(item.Article.Title),
							display.Dim("by "+display.AuthorName(item.Article.Author.Name)),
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
