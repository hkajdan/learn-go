# Lesson 1 Setup Guide (Arch Linux + Fish Shell + LazyVim)

## 🐧 Arch Linux Go Installation

### 1. Install Go (Arch Linux Method)

Since you're on Arch Linux, use the official package:

```fish
# Install Go using pacman
sudo pacman -S go

# Verify installation
go version
```

Should output something like: `go version go1.21.x linux/amd64`

### 2. Set Up Your Workspace (Fish Shell)

```fish
# Create a workspace directory
mkdir -p ~/go-workspace
cd ~/go-workspace

# Set GOPATH for fish shell
set -Ux GOPATH $HOME/go-workspace
set -Ux PATH $PATH $GOPATH/bin

# Add to your fish config for persistence
echo "set -gx GOPATH $HOME/go-workspace" >> ~/.config/fish/config.fish
echo "set -gx PATH $PATH $GOPATH/bin" >> ~/.config/fish/config.fish
```

### 3. Configure Fish Shell Completions

```fish
# Install Go fish completions
mkdir -p ~/.config/fish/completions
go install github.com/cheat/fish-go@latest
```

## 🎣 Running the Exercises

### For Exercise 01:

```fish
cd lessons/lesson-01/ex-01
go run main.go
```

### For Exercise 02:

```fish
cd lessons/lesson-01/ex-02
go run main.go
```

## ⚡ LazyVim Setup for Go

Since you use LazyVim, here's how to configure it for Go development:

### 1. Install Go Plugins

Add this to your LazyVim plugins (usually in `~/.config/nvim/lua/plugins/go.lua`):

```lua
return {
  {
    'ray-x/go.nvim',
    dependencies = {
      'ray-x/guihua.lua',
      'neovim/nvim-lspconfig',
      'nvim-treesitter/nvim-treesitter',
    },
    config = function()
      require('go').setup()
    end,
    event = {'CmdlineEnter'},
    ft = {'go', 'gomod'},
    build = function()
      require('go.install').update_all_sync()
    end,
  },
  {
    'nvim-treesitter/nvim-treesitter',
    opts = {
      ensure_installed = {'go', 'gomod', 'gowork', 'gosum'},
    },
  },
}
```

### 2. Add Key Mappings

Add these to your keymaps configuration:

```lua
-- Go-specific keymaps
vim.api.nvim_set_keymap('n', '<leader>gt', '<cmd>lua require("go.test").run()<CR>', {noremap = true, silent = true, desc = "Run Go Test"})
vim.api.nvim_set_keymap('n', '<leader>gb', '<cmd>lua require("go.debug").debug()<CR>', {noremap = true, silent = true, desc = "Debug Go"})
vim.api.nvim_set_keymap('n', '<leader>gi', '<cmd>lua require("go.install").update_all_sync()<CR>', {noremap = true, silent = true, desc = "Update Go Tools"})
```

### 3. Recommended LazyVim Plugins

- **go.nvim** - Full Go language support
- **nvim-lspconfig** - LSP configuration  
- **nvim-treesitter** - Syntax highlighting
- **null-ls.nvim** - Formatting and linting

## 🐟 Common Commands (Fish Shell)

```fish
# Run a Go program
go run main.go

# Build a Go program
go build main.go

# Format your code (fish syntax)
go fmt ./...

# Check for syntax errors
go vet ./...

# Run tests (you'll learn about this later)
go test ./...

# Initialize a Go module
go mod init github.com/yourusername/lesson1

# Tidy up dependencies
go mod tidy
```

## 🔧 Troubleshooting (Arch Linux Specific)

**Issue: "command not found: go"**
```fish
# Make sure Go is installed
pacman -Q go

# Check if it's in your PATH
which go

# If not, add it to fish
set -Ux PATH $PATH /usr/bin/go
```

**Issue: Permission denied**
```fish
# Arch Linux uses different permissions
chmod +x main.go

# Or run with sudo if needed
sudo go run main.go
```

**Issue: Missing dependencies**
```fish
# Initialize a module first
go mod init lesson1

# Then tidy up
go mod tidy
```

**Issue: Fish shell completions not working**
```fish
# Reinstall completions
rm -rf ~/.config/fish/completions/go.fish
mkdir -p ~/.config/fish/completions
go install github.com/cheat/fish-go@latest
```

## 💡 LazyVim Specific Tips

### Debugging in LazyVim

1. **Set breakpoints**: `:lua require('dap').toggle_breakpoint()`
2. **Start debugging**: `:lua require('go.debug').debug()`
3. **Continue debugging**: `:DapContinue`
4. **Step over**: `:DapStepOver`
5. **Step into**: `:DapStepInto`

### Code Navigation

- `gd` - Go to definition
- `gr` - Show references  
- `K` - Show documentation
- `<leader>ca` - Code actions
- `<leader>rn` - Rename symbol

### Formatting & Linting

- `:Format` - Format current buffer
- `:lua vim.lsp.buf.format()` - LSP formatting
- `:lua vim.lsp.buf.code_action()` - Code actions

### Testing

- `:GoTest` - Run tests
- `:GoTestFunc` - Run test for current function
- `:GoCover` - Show test coverage

## 🎯 Next Steps

1. **Install Go** using the Arch Linux method above
2. **Configure fish shell** with the provided commands
3. **Set up LazyVim** for Go development (add the plugins)
4. **Restart your terminal** to apply fish shell changes
5. **Start with Exercise 00** to understand the syntax
6. **Move to Exercise 01** (main exercise)
7. **Try Exercise 02** if you want a challenge

**Pro Tip for TypeScript Devs:**
- Go's `:=` is like TypeScript's type inference
- Go's `interface{}` is like TypeScript's `any`
- Go's error handling (multiple returns) is very different from try/catch!

Happy coding on Arch with fish and LazyVim! 🐟🐧🚀