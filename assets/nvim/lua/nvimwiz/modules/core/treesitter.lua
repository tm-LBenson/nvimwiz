local M = {}

function M.parsers()
  local cfg = require("nvimwiz.generated.config")
  local list = {"lua", "vim", "vimdoc", "query", "markdown", "markdown_inline"}
  local groups = {
    typescript = {"javascript", "typescript", "tsx"}, python = {"python"}, web = {"html", "css", "json"},
    go = {"go", "gomod", "gosum"}, bash = {"bash"},
  }
  for _, key in ipairs({"typescript", "python", "web", "go", "bash"}) do
    if (cfg.lsp or {})[key] then vim.list_extend(list, groups[key]) end
  end
  return list
end

function M.spec()
  return {{
    "nvim-treesitter/nvim-treesitter", branch = "main", lazy = false, build = ":TSUpdate",
    config = function()
      require("nvim-treesitter").setup({})
      vim.api.nvim_create_autocmd("FileType", {
        group = vim.api.nvim_create_augroup("nvimwiz_treesitter", {clear = true}),
        callback = function(args)
          local buftype = vim.bo[args.buf].buftype
          if buftype ~= "" and buftype ~= "help" then return end
          local lang = vim.treesitter.language.get_lang(vim.bo[args.buf].filetype)
          if not lang then return end
          local ok, available = pcall(vim.treesitter.language.add, lang)
          if not ok or not available then return end
          vim.treesitter.start(args.buf, lang)
          vim.bo[args.buf].indentexpr = "v:lua.require'nvim-treesitter'.indentexpr()"
        end,
      })
    end,
  }}
end

function M.install()
  local ok, err = pcall(function()
    require("nvim-treesitter").install(M.parsers(), {max_jobs = 4}):wait(300000)
  end)
  if not ok then error("Syntax parser installation failed. Check your connection and choose Retry failed.\n" .. tostring(err), 0) end
  local installed = {}
  for _, name in ipairs(require("nvim-treesitter").get_installed()) do installed[name] = true end
  for _, name in ipairs(M.parsers()) do
    if not installed[name] then error("Could not install the " .. name .. " syntax parser") end
  end
end

return M
