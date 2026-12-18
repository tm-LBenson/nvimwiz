local M = {}

function M.servers(wants)
  local names = {}
  local groups = {
    typescript = {"ts_ls"}, python = {"pyright"}, web = {"html", "cssls", "jsonls"},
    emmet = {"emmet_language_server"}, go = {"gopls"}, bash = {"bashls"}, lua = {"lua_ls"},
  }
  for _, key in ipairs({"typescript", "python", "web", "emmet", "go", "bash", "lua"}) do
    if wants[key] then vim.list_extend(names, groups[key]) end
  end
  return names
end

function M.spec()
  return {{
    "neovim/nvim-lspconfig",
    dependencies = {"mason-org/mason.nvim", "mason-org/mason-lspconfig.nvim", "hrsh7th/cmp-nvim-lsp"},
    config = function()
      local cfg = require("nvimwiz.generated.config")
      local servers = M.servers(cfg.lsp or {})
      require("mason").setup({})
      local caps = require("nvimwiz.lsp").capabilities()
      for _, name in ipairs(servers) do
        local opts = {capabilities = caps}
        if name == "lua_ls" then
          opts.settings = {Lua = {diagnostics = {globals = {"vim"}}, workspace = {checkThirdParty = false}, telemetry = {enable = false}}}
        end
        vim.lsp.config(name, opts)
      end
      require("mason-lspconfig").setup({ensure_installed = servers, automatic_enable = servers})
      vim.api.nvim_create_autocmd("LspAttach", {
        group = vim.api.nvim_create_augroup("nvimwiz_lsp", {clear = true}),
        callback = function(args) require("nvimwiz.lsp").on_attach(nil, args.buf) end,
      })
    end,
  }}
end

function M.install()
  local registry = require("mason-registry")
  local ready, refreshed = false, false
  registry.refresh(function(success) refreshed = success; ready = true end)
  if not vim.wait(120000, function() return ready end, 50) or not refreshed then error("Could not download the language-server list. Check your internet connection and try again.") end
  local mapping = require("mason-lspconfig.mappings").get_mason_map().lspconfig_to_package
  local servers = M.servers(require("nvimwiz.generated.config").lsp or {})
  for _, name in ipairs(servers) do
    local package_name = mapping[name]
    if not package_name then error("No installer found for " .. name) end
    local pkg = registry.get_package(package_name)
    if not pkg:is_installed() then
      print("Installing " .. package_name)
      local done, success, failure = false, false, nil
      pkg:install({}, function(ok, err) success = ok; failure = err; done = true end)
      if not vim.wait(300000, function() return done end, 100) then error("Timed out installing " .. package_name) end
      if not success then error("Could not install " .. package_name .. ": " .. tostring(failure)) end
    end
  end
end

return M
