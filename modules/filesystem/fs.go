package filesystem

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rafi/SySToolkiT/internal/common"
)

const (
	BlockSize      = 4096 // 4 KB blocks
	DiskFileName   = "disk.bin"
	MaxBlocks      = 1024 // Maximum number of blocks in filesystem
	MaxFiles       = 64   // Maximum number of files
	InodesPerBlock = BlockSize / InodeSize
	SuperblockSize = BlockSize
	InodeSize      = 128  // Size of inode structure
	MaxFileNameLen = 255  // Maximum filename length
	RootInode      = 0    // Root directory inode number
)

// Superblock contains filesystem metadata
type Superblock struct {
	Magic          uint32    // Magic number to identify filesystem
	Version        uint32    // Filesystem version
	BlockSize      uint32    // Block size in bytes
	TotalBlocks    uint32    // Total number of blocks
	FreeBlocks     uint32    // Number of free blocks
	TotalInodes    uint32    // Total number of inodes
	FreeInodes     uint32    // Number of free inodes
	RootInode      uint32    // Root directory inode number
	LastMountTime  int64     // Last mount time (Unix timestamp)
	LastWriteTime  int64     // Last write time (Unix timestamp)
	Reserved       [BlockSize - 64]byte // Reserved space
}

// Inode represents a file or directory
type Inode struct {
	Mode        uint16   // File mode (regular file, directory, etc.)
	UID         uint16   // User ID
	GID         uint16   // Group ID
	Size        uint32   // File size in bytes
	Blocks      uint32   // Number of blocks used
	CreateTime  int64    // Creation time (Unix timestamp)
	ModifyTime  int64    // Modification time (Unix timestamp)
	AccessTime  int64    // Access time (Unix timestamp)
	DirectBlocks [12]uint32 // Direct block pointers
	IndirectBlock uint32   // Indirect block pointer
	Reserved    [InodeSize - 88]byte // Reserved space
}

// DirectoryEntry represents a directory entry
type DirectoryEntry struct {
	Inode   uint32 // Inode number
	NameLen uint16 // Length of filename
	Name    [MaxFileNameLen]byte // Filename (null-terminated)
}

// FileSystem represents the virtual filesystem
type FileSystem struct {
	diskFile    *os.File
	superblock  Superblock
	inodes      []Inode
	bitmap      []byte // Free block bitmap
	initialized bool
}

// NewFileSystem creates a new filesystem instance
func NewFileSystem() *FileSystem {
	return &FileSystem{
		initialized: false,
	}
}

// Init initializes a new filesystem on disk.bin
func (fs *FileSystem) Init() error {
	common.Logger.Println("Initializing filesystem")

	// Check if disk already exists
	if _, err := os.Stat(DiskFileName); err == nil {
		return fmt.Errorf("disk file '%s' already exists. Use 'oslab fs format' to recreate", DiskFileName)
	}

	// Create disk file
	file, err := os.Create(DiskFileName)
	if err != nil {
		return fmt.Errorf("failed to create disk file: %w", err)
	}
	defer file.Close()

	// Initialize superblock
	fs.superblock = Superblock{
		Magic:         0xDEADBEEF, // Magic number
		Version:        1,
		BlockSize:      BlockSize,
		TotalBlocks:    MaxBlocks,
		FreeBlocks:     MaxBlocks - 1, // Reserve block 0 for superblock
		TotalInodes:    MaxFiles,
		FreeInodes:     MaxFiles - 1, // Reserve inode 0 for root
		RootInode:      RootInode,
		LastMountTime:  time.Now().Unix(),
		LastWriteTime:  time.Now().Unix(),
	}

	// Write superblock to block 0
	if err := fs.writeSuperblock(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("failed to sync disk file: %w", err)
	}

	// Initialize inode table (starts at block 1)
	fs.inodes = make([]Inode, MaxFiles)
	
	// Create root directory inode
	rootInode := Inode{
		Mode:       0o755 | 0o40000, // Directory mode
		Size:       0,
		Blocks:     0,
		CreateTime: time.Now().Unix(),
		ModifyTime: time.Now().Unix(),
		AccessTime: time.Now().Unix(),
	}
	fs.inodes[RootInode] = rootInode

	// Write inode table
	if err := fs.writeInodeTable(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("failed to sync disk file: %w", err)
	}

	// Initialize free block bitmap (starts after inode table)
	// Calculate how many blocks we need for inodes
	inodeBlocks := uint32((MaxFiles * InodeSize + BlockSize - 1) / BlockSize)
	bitmapStartBlock := uint32(1) + inodeBlocks
	bitmapBlocks := uint32((MaxBlocks + 7) / 8 / BlockSize) // Bits needed / bytes per block
	if bitmapBlocks == 0 {
		bitmapBlocks = 1
	}

	fs.bitmap = make([]byte, bitmapBlocks*BlockSize)
	// Mark superblock and inode blocks as used
	for i := uint32(0); i < bitmapStartBlock+bitmapBlocks; i++ {
		byteIdx := i / 8
		bitIdx := i % 8
		fs.bitmap[byteIdx] |= 1 << bitIdx
	}

	// Write bitmap
	if err := fs.writeBitmap(file, bitmapStartBlock); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("failed to sync disk file: %w", err)
	}

	// Zero out remaining blocks
	zeroBlock := make([]byte, BlockSize)
	dataStartBlock := bitmapStartBlock + bitmapBlocks
	for i := dataStartBlock; i < MaxBlocks; i++ {
		if _, err := file.WriteAt(zeroBlock, int64(i*BlockSize)); err != nil {
			return fmt.Errorf("failed to zero block %d: %w", i, err)
		}
	}

	// Update file size
	if err := file.Truncate(int64(MaxBlocks * BlockSize)); err != nil {
		return fmt.Errorf("failed to set disk size: %w", err)
	}

	fs.initialized = true
	common.Logger.Printf("Filesystem initialized: %d blocks, %d inodes\n", MaxBlocks, MaxFiles)
	return nil
}

// Mount opens and loads the filesystem
func (fs *FileSystem) Mount() error {
	if fs.initialized {
		return nil // Already mounted
	}

	file, err := os.OpenFile(DiskFileName, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("failed to open disk file: %w", err)
	}
	fs.diskFile = file

	// Read superblock
	if err := fs.readSuperblock(); err != nil {
		file.Close()
		return fmt.Errorf("failed to read superblock: %w", err)
	}

	// Validate magic number
	if fs.superblock.Magic != 0xDEADBEEF {
		file.Close()
		return fmt.Errorf("invalid filesystem magic number")
	}

	// Read inode table
	if err := fs.readInodeTable(); err != nil {
		file.Close()
		return fmt.Errorf("failed to read inode table: %w", err)
	}

	// Read bitmap
	if err := fs.readBitmap(); err != nil {
		file.Close()
		return fmt.Errorf("failed to read bitmap: %w", err)
	}

	fs.initialized = true
	common.Logger.Println("Filesystem mounted")
	return nil
}

// Unmount closes the filesystem
func (fs *FileSystem) Unmount() error {
	if !fs.initialized {
		return nil
	}

	if fs.diskFile != nil {
		// Write inode table first
		if err := fs.writeInodeTable(fs.diskFile); err != nil {
			return fmt.Errorf("failed to write inode table on unmount: %w", err)
		}

		// Write bitmap
		inodeBlocks := uint32((MaxFiles * InodeSize + BlockSize - 1) / BlockSize)
		bitmapStartBlock := uint32(1) + inodeBlocks
		if err := fs.writeBitmap(fs.diskFile, bitmapStartBlock); err != nil {
			return fmt.Errorf("failed to write bitmap on unmount: %w", err)
		}

		// Update superblock last
		fs.superblock.LastWriteTime = time.Now().Unix()
		if err := fs.writeSuperblock(fs.diskFile); err != nil {
			return fmt.Errorf("failed to write superblock on unmount: %w", err)
		}
		
		if err := fs.diskFile.Sync(); err != nil {
			return fmt.Errorf("failed to sync on unmount: %w", err)
		}

		fs.diskFile.Close()
		fs.diskFile = nil
	}

	fs.initialized = false
	common.Logger.Println("Filesystem unmounted")
	return nil
}

// ListFiles lists all files in the root directory
func (fs *FileSystem) ListFiles() ([]string, error) {
	if err := fs.ensureMounted(); err != nil {
		return nil, err
	}

	// Read root directory
	entries, err := fs.readDirectory(RootInode)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.Inode != 0 {
			name := strings.TrimRight(string(entry.Name[:entry.NameLen]), "\x00")
			if name != "" {
				files = append(files, name)
			}
		}
	}

	return files, nil
}

// WriteFile writes content to a file
func (fs *FileSystem) WriteFile(filename string, content string) error {
	if err := fs.ensureMounted(); err != nil {
		return err
	}

	// Validate filename
	if len(filename) > MaxFileNameLen {
		return fmt.Errorf("filename too long (max %d characters)", MaxFileNameLen)
	}

	// Find or create inode for file
	inodeNum, err := fs.findOrCreateFile(RootInode, filename)
	if err != nil {
		return err
	}

	// Allocate blocks for content
	contentBytes := []byte(content)
	neededBlocks := (len(contentBytes) + BlockSize - 1) / BlockSize

	// Get existing blocks
	inode := &fs.inodes[inodeNum]
	existingBlocks := int(inode.Blocks)

	// Free old blocks if file is being overwritten
	if existingBlocks > 0 {
		for i := 0; i < existingBlocks && i < 12; i++ {
			fs.freeBlock(inode.DirectBlocks[i])
		}
	}

	// Allocate new blocks
	blocks := make([]uint32, neededBlocks)
	for i := 0; i < neededBlocks; i++ {
		block, err := fs.allocateBlock()
		if err != nil {
			// Free already allocated blocks on error
			for j := 0; j < i; j++ {
				fs.freeBlock(blocks[j])
			}
			return fmt.Errorf("failed to allocate block: %w", err)
		}
		blocks[i] = block
		if i < 12 {
			inode.DirectBlocks[i] = block
		}
	}

	// Write content to blocks
	for i, block := range blocks {
		offset := int64(block * BlockSize)
		start := i * BlockSize
		end := start + BlockSize
		if end > len(contentBytes) {
			end = len(contentBytes)
		}

		blockData := make([]byte, BlockSize)
		copy(blockData, contentBytes[start:end])
		if _, err := fs.diskFile.WriteAt(blockData, offset); err != nil {
			return fmt.Errorf("failed to write block: %w", err)
		}
	}

	// Update inode
	inode.Size = uint32(len(contentBytes))
	inode.Blocks = uint32(neededBlocks)
	inode.Mode = 0o644 // Regular file
	inode.ModifyTime = time.Now().Unix()
	inode.AccessTime = time.Now().Unix()

	// Update directory entry
	if err := fs.updateDirectoryEntry(RootInode, filename, inodeNum); err != nil {
		return err
	}

	// Write only the changed inode (more efficient and safer)
	if err := fs.writeSingleInode(inodeNum); err != nil {
		return fmt.Errorf("failed to write inode: %w", err)
	}
	
	// Write bitmap
	inodeBlocks := uint32((MaxFiles * InodeSize + BlockSize - 1) / BlockSize)
	bitmapStartBlock := uint32(1) + inodeBlocks
	if err := fs.writeBitmap(fs.diskFile, bitmapStartBlock); err != nil {
		return fmt.Errorf("failed to write bitmap: %w", err)
	}

	fs.superblock.FreeBlocks -= uint32(neededBlocks - existingBlocks)
	fs.superblock.LastWriteTime = time.Now().Unix()
	if err := fs.writeSuperblock(fs.diskFile); err != nil {
		return fmt.Errorf("failed to write superblock: %w", err)
	}
	
	if err := fs.diskFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync disk: %w", err)
	}

	common.Logger.Printf("Wrote %d bytes to '%s' (inode %d)\n", len(contentBytes), filename, inodeNum)
	return nil
}

// ReadFile reads content from a file
func (fs *FileSystem) ReadFile(filename string) (string, error) {
	if err := fs.ensureMounted(); err != nil {
		return "", err
	}

	// Find file inode
	inodeNum, err := fs.findFile(RootInode, filename)
	if err != nil {
		return "", err
	}

	inode := &fs.inodes[inodeNum]
	if inode.Mode&0o40000 != 0 {
		return "", fmt.Errorf("'%s' is a directory", filename)
	}

	// Read blocks
	var content []byte
	for i := uint32(0); i < inode.Blocks && i < 12; i++ {
		block := inode.DirectBlocks[i]
		blockData := make([]byte, BlockSize)
		offset := int64(block * BlockSize)
		if _, err := fs.diskFile.ReadAt(blockData, offset); err != nil {
			return "", fmt.Errorf("failed to read block: %w", err)
		}

		remaining := int(inode.Size) - len(content)
		if remaining > BlockSize {
			remaining = BlockSize
		}
		content = append(content, blockData[:remaining]...)
		if len(content) >= int(inode.Size) {
			break
		}
	}

	// Update access time
	inode.AccessTime = time.Now().Unix()

	return string(content), nil
}

// DeleteFile deletes a file
func (fs *FileSystem) DeleteFile(filename string) error {
	if err := fs.ensureMounted(); err != nil {
		return err
	}

	// Find file inode
	inodeNum, err := fs.findFile(RootInode, filename)
	if err != nil {
		return err
	}

	inode := &fs.inodes[inodeNum]

	// Free blocks
	for i := uint32(0); i < inode.Blocks && i < 12; i++ {
		fs.freeBlock(inode.DirectBlocks[i])
	}

	// Free inode
	fs.freeInode(inodeNum)

	// Remove directory entry
	if err := fs.removeDirectoryEntry(RootInode, filename); err != nil {
		return err
	}

	// Write only the changed inode
	if err := fs.writeSingleInode(inodeNum); err != nil {
		return fmt.Errorf("failed to write inode: %w", err)
	}
	
	// Update root directory inode if it changed
	if err := fs.writeSingleInode(RootInode); err != nil {
		return fmt.Errorf("failed to write root inode: %w", err)
	}
	
	// Write bitmap
	inodeBlocks := uint32((MaxFiles * InodeSize + BlockSize - 1) / BlockSize)
	bitmapStartBlock := uint32(1) + inodeBlocks
	if err := fs.writeBitmap(fs.diskFile, bitmapStartBlock); err != nil {
		return fmt.Errorf("failed to write bitmap: %w", err)
	}

	fs.superblock.FreeBlocks += inode.Blocks
	fs.superblock.FreeInodes++
	fs.superblock.LastWriteTime = time.Now().Unix()
	if err := fs.writeSuperblock(fs.diskFile); err != nil {
		return fmt.Errorf("failed to write superblock: %w", err)
	}
	
	if err := fs.diskFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync disk: %w", err)
	}

	common.Logger.Printf("Deleted file '%s' (inode %d)\n", filename, inodeNum)
	return nil
}

// Helper functions

func (fs *FileSystem) ensureMounted() error {
	if !fs.initialized {
		return fs.Mount()
	}
	return nil
}

func (fs *FileSystem) writeSuperblock(file *os.File) error {
	data := make([]byte, BlockSize)
	binary.LittleEndian.PutUint32(data[0:], fs.superblock.Magic)
	binary.LittleEndian.PutUint32(data[4:], fs.superblock.Version)
	binary.LittleEndian.PutUint32(data[8:], fs.superblock.BlockSize)
	binary.LittleEndian.PutUint32(data[12:], fs.superblock.TotalBlocks)
	binary.LittleEndian.PutUint32(data[16:], fs.superblock.FreeBlocks)
	binary.LittleEndian.PutUint32(data[20:], fs.superblock.TotalInodes)
	binary.LittleEndian.PutUint32(data[24:], fs.superblock.FreeInodes)
	binary.LittleEndian.PutUint32(data[28:], fs.superblock.RootInode)
	binary.LittleEndian.PutUint64(data[32:], uint64(fs.superblock.LastMountTime))
	binary.LittleEndian.PutUint64(data[40:], uint64(fs.superblock.LastWriteTime))
	n, err := file.WriteAt(data, 0)
	if err != nil {
		return fmt.Errorf("failed to write superblock: %w (wrote %d bytes)", err, n)
	}
	// Verify write
	verify := make([]byte, 4)
	if n, err := file.ReadAt(verify, 0); err == nil && n >= 4 {
		writtenMagic := binary.LittleEndian.Uint32(verify)
		if writtenMagic != fs.superblock.Magic {
			return fmt.Errorf("superblock verification failed: wrote 0x%x but read back 0x%x", fs.superblock.Magic, writtenMagic)
		}
	}
	return nil
}

func (fs *FileSystem) readSuperblock() error {
	data := make([]byte, BlockSize)
	n, err := fs.diskFile.ReadAt(data, 0)
	if err != nil {
		return fmt.Errorf("failed to read superblock: %w (read %d bytes)", err, n)
	}
	if n < 48 {
		return fmt.Errorf("incomplete superblock read: got %d bytes, expected at least 48", n)
	}
	fs.superblock.Magic = binary.LittleEndian.Uint32(data[0:])
	fs.superblock.Version = binary.LittleEndian.Uint32(data[4:])
	fs.superblock.BlockSize = binary.LittleEndian.Uint32(data[8:])
	fs.superblock.TotalBlocks = binary.LittleEndian.Uint32(data[12:])
	fs.superblock.FreeBlocks = binary.LittleEndian.Uint32(data[16:])
	fs.superblock.TotalInodes = binary.LittleEndian.Uint32(data[20:])
	fs.superblock.FreeInodes = binary.LittleEndian.Uint32(data[24:])
	fs.superblock.RootInode = binary.LittleEndian.Uint32(data[28:])
	fs.superblock.LastMountTime = int64(binary.LittleEndian.Uint64(data[32:]))
	fs.superblock.LastWriteTime = int64(binary.LittleEndian.Uint64(data[40:]))
	return nil
}

func (fs *FileSystem) writeSingleInode(inodeNum uint32) error {
	if inodeNum >= MaxFiles {
		return fmt.Errorf("inode number %d out of range", inodeNum)
	}
	blockNum := 1 + (int(inodeNum)*InodeSize)/BlockSize
	if blockNum <= 0 || blockNum >= MaxBlocks {
		return fmt.Errorf("invalid block number %d for inode %d (must be 1-%d)", blockNum, inodeNum, MaxBlocks-1)
	}
	if blockNum == 0 {
		return fmt.Errorf("attempted to write inode to block 0 (superblock)")
	}
	offsetInBlock := (int(inodeNum) * InodeSize) % BlockSize
	blockOffset := int64(blockNum * BlockSize)
	

	// Read existing block
	blockData := make([]byte, BlockSize)
	if _, err := fs.diskFile.ReadAt(blockData, blockOffset); err != nil {
		return fmt.Errorf("failed to read block %d for inode %d: %w", blockNum, inodeNum, err)
	}

	// Write inode to block
	inodeData := fs.serializeInode(&fs.inodes[inodeNum])
	copy(blockData[offsetInBlock:], inodeData)

	if _, err := fs.diskFile.WriteAt(blockData, blockOffset); err != nil {
		return fmt.Errorf("failed to write inode %d to block %d: %w", inodeNum, blockNum, err)
	}
	return nil
}

func (fs *FileSystem) writeInodeTable(file *os.File) error {
	for i := 0; i < MaxFiles; i++ {
		blockNum := 1 + (i*InodeSize)/BlockSize
		if blockNum == 0 {
			return fmt.Errorf("attempted to write inode table to block 0 (superblock)")
		}
		offsetInBlock := (i * InodeSize) % BlockSize
		blockOffset := int64(blockNum * BlockSize)

		// Read existing block
		blockData := make([]byte, BlockSize)
		if i%InodesPerBlock == 0 {
			// First inode in block, read existing or use zero
			if _, err := file.ReadAt(blockData, blockOffset); err != nil && err.Error() != "EOF" {
				// Block doesn't exist yet, use zero
			}
		} else {
			if _, err := file.ReadAt(blockData, blockOffset); err != nil {
				return fmt.Errorf("failed to read block %d for inode %d: %w", blockNum, i, err)
			}
		}

		// Write inode to block
		inodeData := fs.serializeInode(&fs.inodes[i])
		copy(blockData[offsetInBlock:], inodeData)

		if _, err := file.WriteAt(blockData, blockOffset); err != nil {
			return fmt.Errorf("failed to write inode %d to block %d: %w", i, blockNum, err)
		}
	}
	return nil
}

func (fs *FileSystem) readInodeTable() error {
	fs.inodes = make([]Inode, MaxFiles)
	for i := 0; i < MaxFiles; i++ {
		blockNum := 1 + (i*InodeSize)/BlockSize
		offsetInBlock := (i * InodeSize) % BlockSize
		blockOffset := int64(blockNum * BlockSize)

		blockData := make([]byte, BlockSize)
		if _, err := fs.diskFile.ReadAt(blockData, blockOffset); err != nil {
			return err
		}

		fs.inodes[i] = fs.deserializeInode(blockData[offsetInBlock : offsetInBlock+InodeSize])
	}
	return nil
}

func (fs *FileSystem) serializeInode(inode *Inode) []byte {
	data := make([]byte, InodeSize)
	binary.LittleEndian.PutUint16(data[0:], inode.Mode)
	binary.LittleEndian.PutUint16(data[2:], inode.UID)
	binary.LittleEndian.PutUint16(data[4:], inode.GID)
	binary.LittleEndian.PutUint32(data[6:], inode.Size)
	binary.LittleEndian.PutUint32(data[10:], inode.Blocks)
	binary.LittleEndian.PutUint64(data[14:], uint64(inode.CreateTime))
	binary.LittleEndian.PutUint64(data[22:], uint64(inode.ModifyTime))
	binary.LittleEndian.PutUint64(data[30:], uint64(inode.AccessTime))
	for i := 0; i < 12; i++ {
		binary.LittleEndian.PutUint32(data[38+i*4:], inode.DirectBlocks[i])
	}
	binary.LittleEndian.PutUint32(data[86:], inode.IndirectBlock)
	return data
}

func (fs *FileSystem) deserializeInode(data []byte) Inode {
	var inode Inode
	inode.Mode = binary.LittleEndian.Uint16(data[0:])
	inode.UID = binary.LittleEndian.Uint16(data[2:])
	inode.GID = binary.LittleEndian.Uint16(data[4:])
	inode.Size = binary.LittleEndian.Uint32(data[6:])
	inode.Blocks = binary.LittleEndian.Uint32(data[10:])
	inode.CreateTime = int64(binary.LittleEndian.Uint64(data[14:]))
	inode.ModifyTime = int64(binary.LittleEndian.Uint64(data[22:]))
	inode.AccessTime = int64(binary.LittleEndian.Uint64(data[30:]))
	for i := 0; i < 12; i++ {
		inode.DirectBlocks[i] = binary.LittleEndian.Uint32(data[38+i*4:])
	}
	inode.IndirectBlock = binary.LittleEndian.Uint32(data[86:])
	return inode
}

func (fs *FileSystem) writeBitmap(file *os.File, startBlock uint32) error {
	bitmapBlocks := (MaxBlocks + 7) / 8 / BlockSize
	if bitmapBlocks == 0 {
		bitmapBlocks = 1
	}
	offset := int64(startBlock * BlockSize)
	_, err := file.WriteAt(fs.bitmap[:bitmapBlocks*BlockSize], offset)
	return err
}

func (fs *FileSystem) readBitmap() error {
	inodeBlocks := uint32((MaxFiles * InodeSize + BlockSize - 1) / BlockSize)
	bitmapStartBlock := uint32(1) + inodeBlocks
	bitmapBlocks := uint32((MaxBlocks + 7) / 8 / BlockSize)
	if bitmapBlocks == 0 {
		bitmapBlocks = 1
	}
	fs.bitmap = make([]byte, bitmapBlocks*BlockSize)
	offset := int64(bitmapStartBlock * BlockSize)
	_, err := fs.diskFile.ReadAt(fs.bitmap, offset)
	return err
}

func (fs *FileSystem) allocateBlock() (uint32, error) {
	bitmapBlocks := (MaxBlocks + 7) / 8 / BlockSize
	if bitmapBlocks == 0 {
		bitmapBlocks = 1
	}
	for i := uint32(0); i < MaxBlocks; i++ {
		byteIdx := i / 8
		bitIdx := i % 8
		if byteIdx >= uint32(len(fs.bitmap)) {
			break
		}
		if fs.bitmap[byteIdx]&(1<<bitIdx) == 0 {
			fs.bitmap[byteIdx] |= 1 << bitIdx
			return i, nil
		}
	}
	return 0, fmt.Errorf("no free blocks available")
}

func (fs *FileSystem) freeBlock(blockNum uint32) {
	if blockNum >= MaxBlocks {
		return
	}
	byteIdx := blockNum / 8
	bitIdx := blockNum % 8
	if byteIdx < uint32(len(fs.bitmap)) {
		fs.bitmap[byteIdx] &^= 1 << bitIdx
	}
}

func (fs *FileSystem) allocateInode() (uint32, error) {
	for i := uint32(0); i < MaxFiles; i++ {
		if fs.inodes[i].Mode == 0 {
			fs.inodes[i].CreateTime = time.Now().Unix()
			fs.inodes[i].ModifyTime = time.Now().Unix()
			fs.inodes[i].AccessTime = time.Now().Unix()
			return i, nil
		}
	}
	return 0, fmt.Errorf("no free inodes available")
}

func (fs *FileSystem) freeInode(inodeNum uint32) {
	if inodeNum < MaxFiles {
		fs.inodes[inodeNum] = Inode{}
	}
}

func (fs *FileSystem) readDirectory(inodeNum uint32) ([]DirectoryEntry, error) {
	inode := &fs.inodes[inodeNum]
	if inode.Mode&0o40000 == 0 {
		return nil, fmt.Errorf("inode %d is not a directory", inodeNum)
	}

	var entries []DirectoryEntry
	entrySize := 4 + 2 + MaxFileNameLen // inode + namelen + name
	entriesPerBlock := BlockSize / entrySize

	// Read directory blocks
	for i := uint32(0); i < inode.Blocks && i < 12; i++ {
		block := inode.DirectBlocks[i]
		blockData := make([]byte, BlockSize)
		offset := int64(block * BlockSize)
		if _, err := fs.diskFile.ReadAt(blockData, offset); err != nil {
			return nil, err
		}

		for j := 0; j < entriesPerBlock; j++ {
			entryOffset := j * entrySize
			if entryOffset+entrySize > BlockSize {
				break
			}
			var entry DirectoryEntry
			entry.Inode = binary.LittleEndian.Uint32(blockData[entryOffset:])
			entry.NameLen = binary.LittleEndian.Uint16(blockData[entryOffset+4:])
			copy(entry.Name[:], blockData[entryOffset+6:entryOffset+6+int(entry.NameLen)])
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

func (fs *FileSystem) findFile(dirInode uint32, filename string) (uint32, error) {
	entries, err := fs.readDirectory(dirInode)
	if err != nil {
		return 0, err
	}

	for _, entry := range entries {
		name := strings.TrimRight(string(entry.Name[:entry.NameLen]), "\x00")
		if name == filename {
			return entry.Inode, nil
		}
	}

	return 0, fmt.Errorf("file '%s' not found", filename)
}

func (fs *FileSystem) findOrCreateFile(dirInode uint32, filename string) (uint32, error) {
	// Try to find existing file
	inodeNum, err := fs.findFile(dirInode, filename)
	if err == nil {
		return inodeNum, nil
	}

	// Create new file
	inodeNum, err = fs.allocateInode()
	if err != nil {
		return 0, err
	}

	// Add to directory
	if err := fs.addDirectoryEntry(dirInode, filename, inodeNum); err != nil {
		fs.freeInode(inodeNum)
		return 0, err
	}

	fs.superblock.FreeInodes--
	return inodeNum, nil
}

func (fs *FileSystem) addDirectoryEntry(dirInodeNum uint32, filename string, inodeNum uint32) error {
	dirInode := &fs.inodes[dirInodeNum]
	entrySize := 4 + 2 + MaxFileNameLen
	entriesPerBlock := BlockSize / entrySize

	// Find empty slot or allocate new block
	var targetBlock uint32
	var targetOffset int

	entries, _ := fs.readDirectory(dirInodeNum)
	for i := 0; i < entriesPerBlock*int(dirInode.Blocks); i++ {
		if i < len(entries) && entries[i].Inode == 0 {
			// Found empty slot
			targetBlock = dirInode.DirectBlocks[i/entriesPerBlock]
			targetOffset = (i % entriesPerBlock) * entrySize
			break
		}
	}

	if targetBlock == 0 {
		// Need to allocate new block
		block, err := fs.allocateBlock()
		if err != nil {
			return err
		}
		if dirInode.Blocks >= 12 {
			return fmt.Errorf("directory too large")
		}
		dirInode.DirectBlocks[dirInode.Blocks] = block
		dirInode.Blocks++
		targetBlock = block
		targetOffset = 0
		// Zero the new block
		zeroBlock := make([]byte, BlockSize)
		fs.diskFile.WriteAt(zeroBlock, int64(targetBlock*BlockSize))
	}

	// Write entry
	blockData := make([]byte, BlockSize)
	fs.diskFile.ReadAt(blockData, int64(targetBlock*BlockSize))
	binary.LittleEndian.PutUint32(blockData[targetOffset:], inodeNum)
	binary.LittleEndian.PutUint16(blockData[targetOffset+4:], uint16(len(filename)))
	copy(blockData[targetOffset+6:], []byte(filename))
	fs.diskFile.WriteAt(blockData, int64(targetBlock*BlockSize))

	dirInode.Size += uint32(entrySize)
	dirInode.ModifyTime = time.Now().Unix()
	return nil
}

func (fs *FileSystem) updateDirectoryEntry(dirInodeNum uint32, filename string, inodeNum uint32) error {
	// For simplicity, just ensure entry exists (add if not found)
	return fs.addDirectoryEntry(dirInodeNum, filename, inodeNum)
}

func (fs *FileSystem) removeDirectoryEntry(dirInodeNum uint32, filename string) error {
	dirInode := &fs.inodes[dirInodeNum]
	entrySize := 4 + 2 + MaxFileNameLen
	entriesPerBlock := BlockSize / entrySize

	entries, _ := fs.readDirectory(dirInodeNum)
	for i, entry := range entries {
		name := strings.TrimRight(string(entry.Name[:entry.NameLen]), "\x00")
		if name == filename {
			// Clear entry
			blockIdx := i / entriesPerBlock
			offsetInBlock := (i % entriesPerBlock) * entrySize
			block := dirInode.DirectBlocks[blockIdx]
			blockData := make([]byte, BlockSize)
			fs.diskFile.ReadAt(blockData, int64(block*BlockSize))
			binary.LittleEndian.PutUint32(blockData[offsetInBlock:], 0)
			fs.diskFile.WriteAt(blockData, int64(block*BlockSize))
			dirInode.Size -= uint32(entrySize)
			dirInode.ModifyTime = time.Now().Unix()
			return nil
		}
	}

	return fmt.Errorf("entry not found")
}

