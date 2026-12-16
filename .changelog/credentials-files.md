refactor(credentials): read credential and config files through the internal file system module

A profile name may now contain any character that a file name may, such as a space. A credentials file may now be a symlink to a file that only its owner can access, and a write replaces the symlink. A credentials file is now refused if it belongs to another user who is not root, and a config file if other users can change it.
