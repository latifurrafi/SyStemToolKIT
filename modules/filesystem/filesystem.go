package filesystem

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	fs *FileSystem
)

// NewCommand creates the filesystem command
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fs [command]",
		Short: "Virtual filesystem simulator",
		Long: `Educational filesystem simulator with block-based storage.
Creates and manages a virtual disk file (disk.bin) with:
- 4 KB block size
- Superblock, inodes, directory table, and free block bitmap
- Basic file operations: init, ls, read, write, delete`,
	}

	cmd.AddCommand(newInitCommand())
	cmd.AddCommand(newListCommand())
	cmd.AddCommand(newWriteCommand())
	cmd.AddCommand(newReadCommand())
	cmd.AddCommand(newDeleteCommand())

	return cmd
}

func newInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize a new virtual filesystem",
		Long:  "Creates a new disk.bin file and initializes the filesystem structure.",
		RunE:  runInit,
	}
}

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "ls",
		Short: "List files in the virtual filesystem",
		Long:  "Lists all files stored in the root directory of the virtual filesystem.",
		RunE:  runList,
	}
}

func newWriteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "write <file> \"<text>\"",
		Short: "Write text to a file",
		Long:  "Creates or overwrites a file in the virtual filesystem with the specified content.",
		Args:  cobra.ExactArgs(2),
		RunE:  runWrite,
	}
}

func newReadCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "read <file>",
		Short: "Read content from a file",
		Long:  "Reads and displays the content of a file from the virtual filesystem.",
		Args:  cobra.ExactArgs(1),
		RunE:  runRead,
	}
}

func newDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <file>",
		Short: "Delete a file from the virtual filesystem",
		Long:  "Deletes a file and frees its allocated blocks.",
		Args:  cobra.ExactArgs(1),
		RunE:  runDelete,
	}
}

func runInit(cmd *cobra.Command, args []string) error {
	fs = NewFileSystem()
	if err := fs.Init(); err != nil {
		return err
	}
	fmt.Printf("✓ Filesystem initialized successfully\n")
	fmt.Printf("  Disk file: %s\n", DiskFileName)
	fmt.Printf("  Block size: %d bytes\n", BlockSize)
	fmt.Printf("  Total blocks: %d\n", MaxBlocks)
	fmt.Printf("  Total inodes: %d\n", MaxFiles)
	return nil
}

func runList(cmd *cobra.Command, args []string) error {
	fs = NewFileSystem()
	if err := fs.Mount(); err != nil {
		return fmt.Errorf("failed to mount filesystem: %w\n(Hint: Run 'oslab fs init' first)", err)
	}
	defer fs.Unmount()

	files, err := fs.ListFiles()
	if err != nil {
		return fmt.Errorf("failed to list files: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("(empty)")
		return nil
	}

	for _, file := range files {
		fmt.Println(file)
	}

	return nil
}

func runWrite(cmd *cobra.Command, args []string) error {
	filename := args[0]
	content := args[1]

	fs = NewFileSystem()
	if err := fs.Mount(); err != nil {
		return fmt.Errorf("failed to mount filesystem: %w\n(Hint: Run 'oslab fs init' first)", err)
	}
	defer fs.Unmount()

	if err := fs.WriteFile(filename, content); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("✓ Wrote %d bytes to '%s'\n", len(content), filename)
	return nil
}

func runRead(cmd *cobra.Command, args []string) error {
	filename := args[0]

	fs = NewFileSystem()
	if err := fs.Mount(); err != nil {
		return fmt.Errorf("failed to mount filesystem: %w\n(Hint: Run 'oslab fs init' first)", err)
	}
	defer fs.Unmount()

	content, err := fs.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	fmt.Print(content)
	return nil
}

func runDelete(cmd *cobra.Command, args []string) error {
	filename := args[0]

	fs = NewFileSystem()
	if err := fs.Mount(); err != nil {
		return fmt.Errorf("failed to mount filesystem: %w\n(Hint: Run 'oslab fs init' first)", err)
	}
	defer fs.Unmount()

	if err := fs.DeleteFile(filename); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	fmt.Printf("✓ Deleted '%s'\n", filename)
	return nil
}

