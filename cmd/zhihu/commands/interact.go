package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/client"
	"zhihu-cli-go/internal/display"
	"zhihu-cli-go/internal/model"
)

func RegisterInteract(root *cobra.Command) {
	root.AddCommand(
		cmdVote(),
		cmdFollowQuestion(),
		cmdFollowUser(),
		cmdAsk(),
		cmdPin(),
		cmdArticle(),
		cmdDeleteQuestion(),
		cmdDeletePin(),
		cmdDeleteArticle(),
		cmdCollections(),
		cmdNotifications(),
	)
}

func cmdVote() *cobra.Command {
	var neutral bool
	cmd := &cobra.Command{
		Use:   "vote <answer_id>",
		Short: "点赞答案（--neutral 取消点赞）",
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
			if neutral {
				err = c.VoteNeutral(cmd.Context(), id)
			} else {
				err = c.VoteUp(cmd.Context(), id)
			}
			if err != nil {
				return err
			}
			if neutral {
				display.PrintSuccess(fmt.Sprintf("已取消对答案 %d 的点赞", id))
			} else {
				display.PrintSuccess(fmt.Sprintf("已点赞答案 %d", id))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&neutral, "neutral", false, "取消点赞")
	return cmd
}

func cmdFollowQuestion() *cobra.Command {
	var unfollow bool
	cmd := &cobra.Command{
		Use:   "follow-question <question_id>",
		Short: "关注问题（--unfollow 取关）",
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
			if unfollow {
				err = c.UnfollowQuestion(cmd.Context(), id)
			} else {
				err = c.FollowQuestion(cmd.Context(), id)
			}
			if err != nil {
				return err
			}
			if unfollow {
				display.PrintSuccess(fmt.Sprintf("已取关问题 %d", id))
			} else {
				display.PrintSuccess(fmt.Sprintf("已关注问题 %d", id))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&unfollow, "unfollow", false, "取关")
	return cmd
}

func cmdFollowUser() *cobra.Command {
	var unfollow bool
	cmd := &cobra.Command{
		Use:   "follow-user <url_token>",
		Short: "关注用户（--unfollow 取关）",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if unfollow {
				err = c.UnfollowUser(cmd.Context(), args[0])
			} else {
				err = c.FollowUser(cmd.Context(), args[0])
			}
			if err != nil {
				return err
			}
			if unfollow {
				display.PrintSuccess("已取关 @" + args[0])
			} else {
				display.PrintSuccess("已关注 @" + args[0])
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&unfollow, "unfollow", false, "取关")
	return cmd
}

func cmdAsk() *cobra.Command {
	var detail string
	var detailFile string
	var topicIDs []string
	var images []string

	cmd := &cobra.Command{
		Use:   "ask <标题>",
		Short: "提问",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if detailFile != "" {
				var err error
				detail, err = resolveContent(nil, 0, detailFile)
				if err != nil {
					return err
				}
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			imgs, err := uploadImages(cmd, c, images, "question")
			if err != nil {
				return err
			}
			result, err := c.CreateQuestion(cmd.Context(), args[0], detail, topicIDs, imgs)
			if err != nil {
				return err
			}
			display.PrintSuccess("问题发布成功")
			if id, ok := result["id"]; ok {
				display.PrintInfo(fmt.Sprintf("问题 ID: %v", id))
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&detail, "detail", "d", "", "问题详情")
	cmd.Flags().StringVar(&detailFile, "detail-file", "", "从文件读取问题详情（- 表示 stdin）")
	cmd.Flags().StringArrayVarP(&topicIDs, "topic", "t", nil, "话题 ID（可多次指定）")
	cmd.Flags().StringArrayVarP(&images, "image", "i", nil, "图片路径（可多次指定）")
	return cmd
}

func cmdPin() *cobra.Command {
	var content string
	var contentFile string
	var images []string

	cmd := &cobra.Command{
		Use:   "pin <标题>",
		Short: "发想法 (Pin)",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if contentFile != "" {
				var err error
				content, err = resolveContent(nil, 0, contentFile)
				if err != nil {
					return err
				}
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			imgs, err := uploadImages(cmd, c, images, "pin")
			if err != nil {
				return err
			}
			result, err := c.CreatePin(cmd.Context(), args[0], withSignature(content), imgs)
			if err != nil {
				return err
			}
			display.PrintSuccess("想法发布成功")
			if id, ok := result["id"]; ok {
				display.PrintInfo(fmt.Sprintf("Pin ID: %v", id))
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&content, "content", "c", "", "正文内容")
	cmd.Flags().StringVar(&contentFile, "content-file", "", "从文件读取正文（- 表示 stdin）")
	cmd.Flags().StringArrayVarP(&images, "image", "i", nil, "图片路径")
	return cmd
}

func cmdArticle() *cobra.Command {
	var topicIDs []string
	var images []string
	var file string

	cmd := &cobra.Command{
		Use:   "article <标题> [正文]",
		Short: "发专栏文章（正文可用 --file 或 stdin）",
		Args:  rangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := resolveContent(args, 1, file)
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			imgs, err := uploadImages(cmd, c, images, "article")
			if err != nil {
				return err
			}
			result, err := c.CreateArticle(cmd.Context(), args[0], withSignature(body), topicIDs, imgs)
			if err != nil {
				return err
			}
			display.PrintSuccess("文章发布成功")
			if id, ok := result["id"]; ok {
				display.PrintInfo(fmt.Sprintf("文章 ID: %v", id))
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVarP(&topicIDs, "topic", "t", nil, "话题 ID")
	cmd.Flags().StringArrayVarP(&images, "image", "i", nil, "图片路径")
	cmd.Flags().StringVarP(&file, "file", "f", "", "从文件读取正文（- 表示 stdin）")
	return cmd
}

func cmdDeleteQuestion() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete-question <id>",
		Short: "删除问题",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			if !yes && !confirm(fmt.Sprintf("确认删除问题 %d？", id)) {
				display.PrintInfo("已取消")
				return nil
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := c.DeleteQuestion(cmd.Context(), id); err != nil {
				return err
			}
			display.PrintSuccess(fmt.Sprintf("问题 %d 已删除", id))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "跳过确认")
	return cmd
}

func cmdDeletePin() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete-pin <id>",
		Short: "删除想法",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			if !yes && !confirm(fmt.Sprintf("确认删除 Pin %d？", id)) {
				display.PrintInfo("已取消")
				return nil
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := c.DeletePin(cmd.Context(), id); err != nil {
				return err
			}
			display.PrintSuccess(fmt.Sprintf("Pin %d 已删除", id))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "跳过确认")
	return cmd
}

func cmdDeleteArticle() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete-article <id>",
		Short: "删除文章",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			if !yes && !confirm(fmt.Sprintf("确认删除文章 %d？", id)) {
				display.PrintInfo("已取消")
				return nil
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := c.DeleteArticle(cmd.Context(), id); err != nil {
				return err
			}
			display.PrintSuccess(fmt.Sprintf("文章 %d 已删除", id))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "跳过确认")
	return cmd
}

func cmdCollections() *cobra.Command {
	var limit int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "collections",
		Short: "我的收藏夹",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			cols, _, err := c.GetCollections(cmd.Context(), 0, limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cols)
			}
			t := display.NewTable("我的收藏夹", "ID", "名称", "内容数")
			for _, col := range cols {
				t.AddRow(fmt.Sprint(col.ID), col.Title, fmt.Sprint(col.ItemCount))
			}
			t.Render()
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdNotifications() *cobra.Command {
	var limit int
	var offset int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "notifications",
		Short: "通知列表",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			notes, _, err := c.GetNotifications(cmd.Context(), offset, limit)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(notes)
			}
			fmt.Println(display.Header("  通知  "))
			for _, n := range notes {
				status := display.Dim("·")
				if !n.IsRead {
					status = display.Accent("●")
				}
				line := formatNotificationLine(n)
				fmt.Printf("%s  [%s]  %s\n", status, display.Dim(n.Type), line)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().IntVar(&offset, "offset", 0, "起始偏移")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

// --- helpers ---

func confirm(prompt string) bool {
	fmt.Printf("%s [y/N] ", display.Dim(prompt))
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	resp := strings.TrimSpace(strings.ToLower(scanner.Text()))
	return resp == "y" || resp == "yes"
}

// formatNotificationLine mirrors Python's _format_notification_line.
func formatNotificationLine(n model.Notification) string {
	c := n.Content
	names := make([]string, 0, len(c.Actors))
	for _, a := range c.Actors {
		if a.Name != "" {
			names = append(names, a.Name)
		}
	}
	verb := strings.TrimSpace(c.Verb)
	target := display.StripHTML(c.Target.Text)

	var line string
	if len(names) > 0 && verb != "" {
		line = strings.Join(names, ", ") + " " + verb
	} else if target != "" {
		line = target
	} else {
		line = verb
	}
	if target != "" && line != target {
		line = line + " · " + target
	}
	line = strings.TrimSpace(line)
	if line == "" {
		line = "—"
	}
	return line
}

func uploadImages(cmd *cobra.Command, c *client.Client, paths []string, source string) ([]model.ImageInfo, error) {
	var infos []model.ImageInfo
	for _, p := range paths {
		info, err := c.UploadImage(cmd.Context(), p, source)
		if err != nil {
			return nil, fmt.Errorf("上传图片 %s 失败: %w", p, err)
		}
		infos = append(infos, *info)
	}
	return infos, nil
}
