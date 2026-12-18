local M = {}

function M.run()
  vim.g.nvimwiz_bootstrap = true
  local errors = {}
  local notify = vim.notify
  vim.notify = function(message, level, opts)
    if level == vim.log.levels.ERROR then table.insert(errors, tostring(message)) end
    notify(message, level, opts)
  end
  local ok, message = xpcall(function()
    require("nvimwiz.loader")
    require("lazy").sync({wait = true, show = false})
    for name, plugin in pairs(require("lazy.core.config").plugins) do
      for _, task in ipairs(plugin._.tasks or {}) do
        if task:has_errors() then error("Could not install " .. name .. ": " .. task.output) end
      end
      if plugin.url and not plugin._.installed then error("Plugin is missing: " .. name) end
    end
    local cfg = require("nvimwiz.generated.config")
    for _, name in ipairs(cfg.modules or {}) do
      local m = require(name)
      if type(m.install) == "function" then m.install() end
    end
    vim.wait(100, function() return false end)
    if #errors > 0 then error(table.concat(errors, "\n")) end
    print("nvimwiz: setup ready (" .. vim.g.nvimwiz_module_count .. " modules)")
  end, debug.traceback)
  vim.notify = notify
  if not ok then
    io.stderr:write(tostring(message) .. "\n")
    vim.cmd("cquit 1")
    return
  end
  vim.cmd("qa!")
end

return M
