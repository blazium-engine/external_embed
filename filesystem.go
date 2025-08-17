package external_embed

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// FileType represents the type of file
type FileType int

const (
	FileTypeRegular FileType = iota
	FileTypeDirectory
	FileTypeSymlink
	FileTypeHardlink
	FileTypeSocket
	FileTypeNamedPipe
	FileTypeDevice
	FileTypeCharDevice
)

// ExtendedFileInfo represents extended file information
type ExtendedFileInfo struct {
	Name               string
	Size               int64
	Mode               os.FileMode
	ModTime            time.Time
	IsDir              bool
	FileType           FileType
	SymlinkTarget      string
	HardlinkCount      int
	Owner              string
	Group              string
	UID                int
	GID                int
	Device             uint64
	Inode              uint64
	ExtendedAttributes map[string][]byte
	AccessControlList  []ACLEntry
}

// ACLEntry represents an Access Control List entry
type ACLEntry struct {
	Type        string // "user", "group", "other", "mask"
	Qualifier   string // username or group name
	Permissions string // "rwx" format
	Allow       bool   // true for allow, false for deny
}

// FilesystemConfig holds configuration for filesystem operations
type FilesystemConfig struct {
	FollowSymlinks    bool
	PreserveSymlinks  bool
	PreserveHardlinks bool
	PreserveOwnership bool
	PreserveACLs      bool
	PreserveXAttrs    bool
	CrossPlatform     bool
}

// DefaultFilesystemConfig returns the default filesystem configuration
func DefaultFilesystemConfig() *FilesystemConfig {
	return &FilesystemConfig{
		FollowSymlinks:    false,
		PreserveSymlinks:  true,
		PreserveHardlinks: true,
		PreserveOwnership: false, // May require elevated privileges
		PreserveACLs:      false, // May not be supported on all platforms
		PreserveXAttrs:    false, // May not be supported on all platforms
		CrossPlatform:     true,
	}
}

// GetExtendedFileInfo gets extended file information
func GetExtendedFileInfo(path string, config *FilesystemConfig) (*ExtendedFileInfo, error) {
	if config == nil {
		config = DefaultFilesystemConfig()
	}

	// Get basic file info
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	extInfo := &ExtendedFileInfo{
		Name:     info.Name(),
		Size:     info.Size(),
		Mode:     info.Mode(),
		ModTime:  info.ModTime(),
		IsDir:    info.IsDir(),
		FileType: determineFileType(info),
	}

	// Get symlink target if applicable
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err == nil {
			extInfo.SymlinkTarget = target
		}
	}

	// Get extended attributes if supported and enabled
	if config.PreserveXAttrs {
		if xattrs, err := getExtendedAttributes(path); err == nil {
			extInfo.ExtendedAttributes = xattrs
		}
	}

	// Get ownership information if supported and enabled
	if config.PreserveOwnership {
		if owner, group, uid, gid, err := getOwnership(path); err == nil {
			extInfo.Owner = owner
			extInfo.Group = group
			extInfo.UID = uid
			extInfo.GID = gid
		}
	}

	// Get ACL information if supported and enabled
	if config.PreserveACLs {
		if acls, err := getAccessControlList(path); err == nil {
			extInfo.AccessControlList = acls
		}
	}

	// Get device and inode information (cross-platform)
	// For now, we'll use basic information that works across platforms
	extInfo.Device = 0
	extInfo.Inode = 0
	extInfo.HardlinkCount = 1

	return extInfo, nil
}

// CreateSymlink creates a symbolic link
func CreateSymlink(target, linkPath string) error {
	// Ensure target exists (for relative links)
	if !filepath.IsAbs(target) {
		absTarget := filepath.Join(filepath.Dir(linkPath), target)
		if _, err := os.Stat(absTarget); os.IsNotExist(err) {
			return fmt.Errorf("target does not exist: %s", absTarget)
		}
	}

	return os.Symlink(target, linkPath)
}

// CreateHardlink creates a hard link
func CreateHardlink(target, linkPath string) error {
	// Ensure target exists
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return fmt.Errorf("target does not exist: %s", target)
	}

	return os.Link(target, linkPath)
}

// SetFileOwnership sets file ownership
func SetFileOwnership(path string, uid, gid int) error {
	return os.Chown(path, uid, gid)
}

// SetFilePermissions sets file permissions
func SetFilePermissions(path string, mode os.FileMode) error {
	return os.Chmod(path, mode)
}

// SetExtendedAttributes sets extended attributes
func SetExtendedAttributes(path string, xattrs map[string][]byte) error {
	for name, value := range xattrs {
		if err := setExtendedAttribute(path, name, value); err != nil {
			return fmt.Errorf("failed to set xattr %s: %w", name, err)
		}
	}
	return nil
}

// SetAccessControlList sets access control list
func SetAccessControlList(path string, acls []ACLEntry) error {
	// This is a simplified implementation
	// In a real implementation, you would use platform-specific ACL APIs
	for _, acl := range acls {
		if err := setACLEntry(path, acl); err != nil {
			return fmt.Errorf("failed to set ACL entry: %w", err)
		}
	}
	return nil
}

// RestoreFileAttributes restores all file attributes from ExtendedFileInfo
func RestoreFileAttributes(path string, extInfo *ExtendedFileInfo, config *FilesystemConfig) error {
	if config == nil {
		config = DefaultFilesystemConfig()
	}

	// Set basic permissions
	if err := SetFilePermissions(path, extInfo.Mode); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	// Set ownership if enabled
	if config.PreserveOwnership && extInfo.UID != -1 && extInfo.GID != -1 {
		if err := SetFileOwnership(path, extInfo.UID, extInfo.GID); err != nil {
			return fmt.Errorf("failed to set ownership: %w", err)
		}
	}

	// Set extended attributes if enabled
	if config.PreserveXAttrs && len(extInfo.ExtendedAttributes) > 0 {
		if err := SetExtendedAttributes(path, extInfo.ExtendedAttributes); err != nil {
			return fmt.Errorf("failed to set extended attributes: %w", err)
		}
	}

	// Set ACLs if enabled
	if config.PreserveACLs && len(extInfo.AccessControlList) > 0 {
		if err := SetAccessControlList(path, extInfo.AccessControlList); err != nil {
			return fmt.Errorf("failed to set ACLs: %w", err)
		}
	}

	// Set modification time
	if err := os.Chtimes(path, extInfo.ModTime, extInfo.ModTime); err != nil {
		return fmt.Errorf("failed to set modification time: %w", err)
	}

	return nil
}

// determineFileType determines the file type from os.FileInfo
func determineFileType(info os.FileInfo) FileType {
	mode := info.Mode()

	switch {
	case mode.IsDir():
		return FileTypeDirectory
	case mode&os.ModeSymlink != 0:
		return FileTypeSymlink
	case mode&os.ModeSocket != 0:
		return FileTypeSocket
	case mode&os.ModeNamedPipe != 0:
		return FileTypeNamedPipe
	case mode&os.ModeDevice != 0:
		if mode&os.ModeCharDevice != 0 {
			return FileTypeCharDevice
		}
		return FileTypeDevice
	default:
		return FileTypeRegular
	}
}

// getExtendedAttributes gets extended attributes (platform-specific)
func getExtendedAttributes(path string) (map[string][]byte, error) {
	// This is a simplified implementation
	// In a real implementation, you would use platform-specific APIs
	// For Linux: syscall.Listxattr, syscall.Getxattr
	// For macOS: syscall.Listxattr, syscall.Getxattr
	// For Windows: GetFileSecurity, GetSecurityDescriptorDacl

	return make(map[string][]byte), nil
}

// setExtendedAttribute sets an extended attribute (platform-specific)
func setExtendedAttribute(path, name string, value []byte) error {
	// This is a simplified implementation
	// In a real implementation, you would use platform-specific APIs
	return nil
}

// getOwnership gets file ownership information (platform-specific)
func getOwnership(path string) (owner, group string, uid, gid int, err error) {
	// This is a simplified implementation
	// In a real implementation, you would use platform-specific APIs
	// For Unix-like systems: syscall.Stat, user.LookupId, user.LookupGroupId
	// For Windows: GetFileSecurity, LookupAccountSid

	return "", "", -1, -1, nil
}

// getAccessControlList gets access control list (platform-specific)
func getAccessControlList(path string) ([]ACLEntry, error) {
	// This is a simplified implementation
	// In a real implementation, you would use platform-specific APIs
	// For Linux: acl_get_file, acl_get_entry
	// For macOS: acl_get_file, acl_get_entry
	// For Windows: GetFileSecurity, GetSecurityDescriptorDacl

	return make([]ACLEntry, 0), nil
}

// setACLEntry sets an ACL entry (platform-specific)
func setACLEntry(path string, acl ACLEntry) error {
	// This is a simplified implementation
	// In a real implementation, you would use platform-specific APIs
	return nil
}

// IsSymlink checks if a path is a symbolic link
func IsSymlink(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

// IsHardlink checks if a path is a hard link
func IsHardlink(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		return false
	}

	// For now, return false as we can't easily determine hardlink status cross-platform
	// In a production system, you'd implement platform-specific logic here
	return false
}

// GetSymlinkTarget gets the target of a symbolic link
func GetSymlinkTarget(path string) (string, error) {
	if !IsSymlink(path) {
		return "", fmt.Errorf("path is not a symbolic link: %s", path)
	}

	return os.Readlink(path)
}

// GetHardlinkCount gets the number of hard links to a file
func GetHardlinkCount(path string) (int, error) {
	_, err := os.Stat(path)
	if err != nil {
		return 0, err
	}

	// For now, return 1 as we can't easily determine hardlink count cross-platform
	// In a production system, you'd implement platform-specific logic here
	return 1, nil
}

// CopySymlink copies a symbolic link
func CopySymlink(src, dst string) error {
	target, err := os.Readlink(src)
	if err != nil {
		return fmt.Errorf("failed to read symlink: %w", err)
	}

	return os.Symlink(target, dst)
}

// CopyHardlink copies a hard link
func CopyHardlink(src, dst string) error {
	return os.Link(src, dst)
}

// ValidateSymlink validates that a symlink target is accessible
func ValidateSymlink(linkPath string) error {
	target, err := os.Readlink(linkPath)
	if err != nil {
		return fmt.Errorf("failed to read symlink: %w", err)
	}

	// Check if target exists
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(linkPath), target)
	}

	if _, err := os.Stat(target); os.IsNotExist(err) {
		return fmt.Errorf("symlink target does not exist: %s", target)
	}

	return nil
}

// GetFileTypeName returns the human-readable name for a file type
func GetFileTypeName(fileType FileType) string {
	switch fileType {
	case FileTypeRegular:
		return "Regular File"
	case FileTypeDirectory:
		return "Directory"
	case FileTypeSymlink:
		return "Symbolic Link"
	case FileTypeHardlink:
		return "Hard Link"
	case FileTypeSocket:
		return "Socket"
	case FileTypeNamedPipe:
		return "Named Pipe"
	case FileTypeDevice:
		return "Device"
	case FileTypeCharDevice:
		return "Character Device"
	default:
		return "Unknown"
	}
}
