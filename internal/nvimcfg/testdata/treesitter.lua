vim.opt.rtp:prepend(assert(arg[1]))
package.preload["nvim-treesitter"] = function()
  return {setup = function() end}
end

require("nvimwiz.modules.core.treesitter").spec()[1].config()

local original_start = vim.treesitter.start
local starts = {}
vim.treesitter.start = function(buf, lang)
  table.insert(starts, {buf = buf, lang = lang})
  return original_start(buf, lang)
end

local function buffer(filetype, buftype)
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_set_current_buf(buf)
  vim.bo[buf].buftype = buftype or ""
  local before = #starts
  vim.bo[buf].filetype = filetype
  assert(#starts == before, "highlighting started for " .. filetype)
  assert(vim.bo[buf].indentexpr == "", "indentation changed for " .. filetype)
  return buf
end

buffer("NvimTree", "nofile")
buffer("TelescopePrompt", "prompt")
buffer("TelescopeResults", "nofile")
buffer("nvimwiz_missing_parser")

local add = vim.treesitter.language.add
vim.treesitter.language.add = function() return nil, "parser unavailable" end
buffer("lua")
vim.treesitter.language.add = function() return false, "parser unavailable" end
buffer("lua")
vim.treesitter.language.add = function() error("parser cannot be loaded") end
buffer("lua")
vim.treesitter.language.add = function() error("special buffers must not request a parser") end
buffer("lua", "nofile")
vim.treesitter.language.add = add

local loaded = add("lua")
if loaded then
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_set_current_buf(buf)
  vim.bo[buf].buftype = ""
  vim.bo[buf].filetype = "lua"
  assert(starts[#starts].buf == buf and starts[#starts].lang == "lua", "Lua highlighting did not start")
  assert(vim.bo[buf].indentexpr:find("nvim%-treesitter"), "Lua indentation was not enabled")
end

print("Treesitter skips plugin panels and missing parsers; available Lua highlighting works")
vim.cmd("qa!")
