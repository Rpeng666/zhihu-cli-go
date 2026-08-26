package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/spf13/cobra"
	"zhihu-cli-go/internal/display"
	"zhihu-cli-go/internal/model"
)

// RegisterExport adds the export-collections command.
func RegisterExport(root *cobra.Command) {
	root.AddCommand(cmdExportCollections())
}

func cmdExportCollections() *cobra.Command {
	var output string
	var format string
	var toStdout bool

	cmd := &cobra.Command{
		Use:   "export-collections",
		Short: "导出全部收藏夹到本地文件（或 --stdout 输出全量 JSON）",
		Long: `递归收藏夹，每篇文章/回答导出为独立 Markdown/JSON 文件。

目录结构：
  <output>/    
    <收藏夹名>/    
      001_文章标题.md
      002_问题标题.md
      ...

使用 --format json 导出为 JSON。使用 --stdout 将全量 JSON 直接打到
标准输出（便于脚本 / AI Agent / 数据管道消费，绕开文件名合法性限制）。`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if toStdout {
				return exportCollectionsJSON(cmd)
			}
			if err := os.MkdirAll(output, 0755); err != nil {
				return fmt.Errorf("创建输出目录失败: %w", err)
			}

			c, err := newClient()
			if err != nil {
				return err
			}

			display.PrintInfo("正在获取收藏夹列表...")
			cols, err := c.AllCollections(cmd.Context())
			if err != nil {
				return fmt.Errorf("获取收藏夹失败: %w", err)
			}
			display.PrintInfo(fmt.Sprintf("找到 %d 个收藏夹", len(cols)))

			for _, col := range cols {
				display.PrintInfo(fmt.Sprintf("导出「%s」...", col.Title))
				items, err := c.AllCollectionItems(cmd.Context(), col.ID.Int64())
				if err != nil {
					fmt.Fprintf(os.Stderr, "  跳过「%s」: %v\n", col.Title, err)
					continue
				}
				display.PrintInfo(fmt.Sprintf("  获取到 %d 项", len(items)))

				colDir := filepath.Join(output, sanitizeFilename(col.Title))
				if colDir == filepath.Join(output, "") {
					colDir = filepath.Join(output, fmt.Sprintf("collection_%d", col.ID.Int64()))
				}
				if err := os.MkdirAll(colDir, 0755); err != nil {
					fmt.Fprintf(os.Stderr, "  创建目录失败: %v\n", err)
					continue
				}

				for i, item := range items {
					var writeErr error
					switch format {
					case "json":
						writeErr = writeItemJSON(colDir, i+1, item)
					default:
						writeErr = writeItemMarkdown(colDir, i+1, item)
					}
					if writeErr != nil {
						fmt.Fprintf(os.Stderr, "  第 %d 项写入失败: %v\n", i+1, writeErr)
					}
				}
			}

			display.PrintSuccess(fmt.Sprintf("导出完成，文件保存在 %s", output))
			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "./collections", "输出目录")
	cmd.Flags().StringVar(&format, "format", "markdown", "输出格式：markdown 或 json")
	cmd.Flags().BoolVar(&toStdout, "stdout", false, "全量 JSON 输出到 stdout（跳过写文件）")
	return cmd
}

func writeItemMarkdown(dir string, idx int, item model.CollectionItem) error {
	var title, filename, content, url, author string
	var voteup int

	switch item.Type {
	case "answer":
		a := item.Answer
		if a == nil {
			return nil
		}
		title = a.Question.Title
		url = fmt.Sprintf("https://www.zhihu.com/question/%d/answer/%d",
			a.Question.ID.Int64(), a.ID.Int64())
		author = a.Author.Name
		voteup = a.VoteupCount
		content = htmlToMarkdown(a.Content)
	case "article":
		ar := item.Article
		if ar == nil {
			return nil
		}
		title = ar.Title
		url = fmt.Sprintf("https://zhuanlan.zhihu.com/p/%d", ar.ID.Int64())
		author = ar.Author.Name
		voteup = ar.VoteupCount
		content = htmlToMarkdown(ar.Content)
	default:
		return nil
	}

	filename = fmt.Sprintf("%03d_%s.md", idx, sanitizeFilename(title))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", title))
	sb.WriteString(fmt.Sprintf("- **作者：** %s\n", author))
	sb.WriteString(fmt.Sprintf("- **赞同：** %d\n", voteup))
	sb.WriteString(fmt.Sprintf("- **原文：** %s\n", url))
	sb.WriteString(fmt.Sprintf("- **导出：** %s\n\n", time.Now().Format("2006-01-02")))
	sb.WriteString("---\n\n")
	sb.WriteString(content)
	sb.WriteString("\n")

	return os.WriteFile(filepath.Join(dir, filename), []byte(sb.String()), 0644)
}

func writeItemJSON(dir string, idx int, item model.CollectionItem) error {
	var title string
	switch item.Type {
	case "answer":
		if item.Answer != nil {
			title = item.Answer.Question.Title
		}
	case "article":
		if item.Article != nil {
			title = item.Article.Title
		}
	}
	filename := fmt.Sprintf("%03d_%s.json", idx, sanitizeFilename(title))
	b, err := json.MarshalIndent(item, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, filename), b, 0644)
}

func htmlToMarkdown(htmlContent string) string {
	if htmlContent == "" {
		return ""
	}
	md, err := htmltomd.ConvertString(htmlContent)
	if err != nil {
		// fallback to plain text strip
		return display.StripHTML(htmlContent)
	}
	return md
}

func sanitizeFilename(name string) string {
	r := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-",
		"?", "-", "\"", "-", "<", "-", ">", "-", "|", "-",
	)
	s := strings.TrimSpace(r.Replace(name))
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// exportCollectionsJSON 把所有收藏夹全量 JSON 输出到 stdout（绕开文件名合法性）。
type collectionExport struct {
	ID      int64               `json:"id"`
	Title   string              `json:"title"`
	Items   []model.CollectionItem `json:"items"`
}

func exportCollectionsJSON(cmd *cobra.Command) error {
	c, err := newClient()
	if err != nil {
		return err
	}
	cols, err := c.AllCollections(cmd.Context())
	if err != nil {
		return fmt.Errorf("获取收藏夹失败: %w", err)
	}
	result := make([]collectionExport, 0, len(cols))
	for _, col := range cols {
		items, err := c.AllCollectionItems(cmd.Context(), col.ID.Int64())
		if err != nil {
			return fmt.Errorf("获取收藏夹 %q 失败: %w", col.Title, err)
		}
		result = append(result, collectionExport{
			ID:    col.ID.Int64(),
			Title: col.Title,
			Items: items,
		})
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetEscapeHTML(false)
	return enc.Encode(result)
}
