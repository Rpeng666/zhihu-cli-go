package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/display"
	"zhihu-cli-go/internal/model"
)

func RegisterUser(root *cobra.Command) {
	root.AddCommand(
		cmdUser(),
		cmdUserAnswers(),
		cmdUserArticles(),
		cmdFollowers(),
		cmdFollowing(),
	)
}

func cmdUser() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "user <url_token>",
		Short: "用户主页",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			u, err := c.GetUserProfile(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(u)
			}
			fmt.Println(display.Header("  " + u.Name + "  "))
			fmt.Printf("@%s\n", display.Dim(u.URLToken))
			if u.Headline != "" {
				fmt.Println(u.Headline)
			}
			if u.Description != "" {
				fmt.Println(display.StripHTML(u.Description))
			}
			fmt.Println()
			fmt.Println(display.StatsLine(
				"回答", display.FormatCount(u.AnswerCount),
				"文章", display.FormatCount(u.ArticlesCount),
				"粉丝", display.FormatCount(u.FollowerCount),
				"关注", display.FormatCount(u.FollowingCount),
				"获赞", display.FormatCount(u.VoteupCount),
			))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdUserAnswers() *cobra.Command {
	var limit int
	var sortBy string
	var all bool
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "user-answers <url_token>",
		Short: "用户的回答列表",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			var answers []model.Answer
			if all {
				answers, err = c.AllUserAnswers(cmd.Context(), args[0], sortBy)
			} else {
				answers, _, err = c.GetUserAnswers(cmd.Context(), args[0], 0, limit, sortBy)
			}
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(answers)
			}
			fmt.Println(display.Header(fmt.Sprintf("  %s 的回答（%d 条）  ", args[0], len(answers))))
			for i, a := range answers {
				renderAnswerRow(i+1, &a)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().StringVar(&sortBy, "sort", "created", "排序: created | voteups")
	cmd.Flags().BoolVar(&all, "all", false, "获取全部（自动翻页）")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdUserArticles() *cobra.Command {
	var limit int
	var all bool
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "user-articles <url_token>",
		Short: "用户的文章列表",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			var articles []model.Article
			var err2 error
			if all {
				articles, err2 = c.AllUserArticles(cmd.Context(), args[0])
			} else {
				articles, _, err2 = c.GetUserArticles(cmd.Context(), args[0], 0, limit)
			}
			if err2 != nil {
				return err2
			}
			if asJSON {
				return printJSON(articles)
			}
			fmt.Println(display.Header(fmt.Sprintf("  %s 的文章（%d 条）  ", args[0], len(articles))))
			for i, a := range articles {
				fmt.Printf("%s  %s  %s\n",
					display.Accent(fmt.Sprintf("%2d", i+1)),
					display.Bold(a.Title),
					display.StatsLine("赞", display.FormatCount(a.VoteupCount)),
				)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().BoolVar(&all, "all", false, "获取全部（自动翻页）")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdFollowers() *cobra.Command {
	var limit int
	var all bool
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "followers <url_token>",
		Short: "用户的粉丝列表",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			var users []model.User
			var err2 error
			if all {
				users, err2 = c.AllFollowers(cmd.Context(), args[0])
			} else {
				users, _, err2 = c.GetFollowers(cmd.Context(), args[0], 0, limit)
			}
			if err2 != nil {
				return err2
			}
			if asJSON {
				return printJSON(users)
			}
			t := display.NewTable(fmt.Sprintf("%s 的粉丝（%d）", args[0], len(users)), "用户名", "简介", "粉丝数")
			for _, u := range users {
				t.AddRow(u.Name, display.Truncate(u.Headline, 40), display.FormatCount(u.FollowerCount))
			}
			t.Render()
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().BoolVar(&all, "all", false, "获取全部（自动翻页）")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}

func cmdFollowing() *cobra.Command {
	var limit int
	var all bool
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "following <url_token>",
		Short: "用户关注的人",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			var users []model.User
			var err2 error
			if all {
				users, err2 = c.AllFollowing(cmd.Context(), args[0])
			} else {
				users, _, err2 = c.GetFollowing(cmd.Context(), args[0], 0, limit)
			}
			if err2 != nil {
				return err2
			}
			if asJSON {
				return printJSON(users)
			}
			t := display.NewTable(fmt.Sprintf("%s 的关注（%d）", args[0], len(users)), "用户名", "简介", "粉丝数")
			for _, u := range users {
				t.AddRow(u.Name, display.Truncate(u.Headline, 40), display.FormatCount(u.FollowerCount))
			}
			t.Render()
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "条数")
	cmd.Flags().BoolVar(&all, "all", false, "获取全部（自动翻页）")
	cmd.Flags().BoolVar(&asJSON, "json", false, "输出原始 JSON")
	return cmd
}
