//go:build windows

package external_embed

import (
	"os"
)

// getExtendedFileInfoWindows gets extended file information for Windows
func getExtendedFileInfoWindows(info os.FileInfo, path string) (*ExtendedFileInfo, error) {
	// On Windows, we'll use basic file information since syscall.Stat_t
	// has different field names and may not be available in all Go versions
	return &ExtendedFileInfo{
		Name:               info.Name(),
		Size:               info.Size(),
		Mode:               info.Mode(),
		ModTime:            info.ModTime(),
		IsDir:              info.IsDir(),
		FileType:           determineFileType(info),
		SymlinkTarget:      "",
		HardlinkCount:      0,
		Owner:              "",
		Group:              "",
		UID:                0,
		GID:                0,
		Device:             0,
		Inode:              0,
		ExtendedAttributes: make(map[string][]byte),
		AccessControlList:  []ACLEntry{},
	}, nil
}

// setFileOwnershipWindows sets file ownership on Windows
func setFileOwnershipWindows(path string, owner, group string) error {
	// On Windows, ownership is typically managed through ACLs
	// This is a simplified implementation
	return nil
}

// setFilePermissionsWindows sets file permissions on Windows
func setFilePermissionsWindows(path string, mode os.FileMode) error {
	return os.Chmod(path, mode)
}

// setExtendedAttributesWindows sets extended attributes on Windows
func setExtendedAttributesWindows(path string, attrs map[string][]byte) error {
	// Windows extended attributes are limited compared to Unix systems
	// This is a placeholder implementation
	return nil
}

// setAccessControlListWindows sets access control list on Windows
func setAccessControlListWindows(path string, acl []ACLEntry) error {
	// Windows ACL implementation would go here
	// This is a placeholder implementation
	return nil
}

// createSymlinkWindows creates a symbolic link on Windows
func createSymlinkWindows(oldname, newname string) error {
	// On Windows, we need to determine if it's a directory or file symlink
	oldInfo, err := os.Stat(oldname)
	if err != nil {
		return err
	}

	if oldInfo.IsDir() {
		return os.Symlink(oldname, newname)
	}
	return os.Symlink(oldname, newname)
}

// createHardlinkWindows creates a hard link on Windows
func createHardlinkWindows(oldname, newname string) error {
	return os.Link(oldname, newname)
}

// getFileTypeWindows determines the file type on Windows
func getFileTypeWindows(info os.FileInfo) FileType {
	if info.IsDir() {
		return FileTypeDirectory
	}

	// Check if it's a symlink
	if info.Mode()&os.ModeSymlink != 0 {
		return FileTypeSymlink
	}

	// Check if it's a device file
	if info.Mode()&os.ModeDevice != 0 {
		return FileTypeDevice
	}

	// Check if it's a named pipe
	if info.Mode()&os.ModeNamedPipe != 0 {
		return FileTypeNamedPipe
	}

	// Check if it's a socket
	if info.Mode()&os.ModeSocket != 0 {
		return FileTypeSocket
	}

	return FileTypeRegular
}
