local cfg = require("nvimwiz.generated.config")

vim.g.mapleader = cfg.leader or " "
vim.g.maplocalleader = cfg.localleader or " "
vim.opt.termguicolors = true
local ln = (cfg.choices or {}).line_numbers or "relative"
vim.opt.number = ln ~= "off"
vim.opt.relativenumber = ln == "relative"
vim.opt.expandtab = true
vim.opt.shiftwidth = 2
vim.opt.tabstop = 2
vim.opt.smartindent = true
vim.opt.signcolumn = "yes"
vim.opt.updatetime = 250
vim.opt.timeoutlen = 400

local lazypath = vim.fn.stdpath("data") .. "/lazy/lazy.nvim"
if not (vim.uv or vim.loop).fs_stat(lazypath) then
  local output = vim.fn.system({"git", "clone", "--filter=blob:none", "--branch=stable", "https://github.com/folke/lazy.nvim.git", lazypath})
  if vim.v.shell_error ~= 0 then error("Could not download the plugin manager: " .. output) end
end
vim.opt.rtp:prepend(lazypath)
local specs, setups = {}, {}
for _, name in ipairs(cfg.modules or {}) do
  local m = require(name)
  if type(m.spec) == "function" then vim.list_extend(specs, m.spec()) end
  if type(m.setup) == "function" then table.insert(setups, m.setup) end
end
vim.g.nvimwiz_module_count = #(cfg.modules or {})
vim.g.nvimwiz_plugin_count = #specs
require("lazy").setup(specs, {
  defaults = {lazy = false},
  checker = {enabled = false},
  change_detection = {enabled = false},
  rocks = {enabled = false},
  ui = {border = "rounded"},
})
for _, setup in ipairs(setups) do setup() end
local user = vim.fn.stdpath("config") .. "/lua/nvimwiz/user.lua"
if vim.fn.filereadable(user) == 1 then require("nvimwiz.user") end
