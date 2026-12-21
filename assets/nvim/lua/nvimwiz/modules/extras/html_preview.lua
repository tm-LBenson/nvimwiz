local M = {}
local server = require("nvimwiz.preview_server")
local uv = vim.uv or vim.loop
local session

local function notify(message, level)
  vim.notify(message, level or vim.log.levels.INFO, {title = "HTML preview"})
end

local function redraw()
  vim.cmd("redrawstatus")
end

function M.is_html(buf)
  buf = buf or vim.api.nvim_get_current_buf()
  if not vim.api.nvim_buf_is_valid(buf) or vim.bo[buf].buftype ~= "" then return false end
  local name = vim.api.nvim_buf_get_name(buf):lower()
  return vim.bo[buf].filetype == "html" or name:match("%.html?$") ~= nil
end

function M.state()
  return session
end

function M.label()
  return session and "Stop preview" or "Go Live"
end

local function close_terminal(active)
  local job, buf, win = active.job, active.buf, active.win
  active.job, active.buf, active.win = nil, nil, nil
  if job then pcall(vim.fn.jobstop, job) end
  if win and vim.api.nvim_win_is_valid(win) then pcall(vim.api.nvim_win_close, win, true) end
  if buf and vim.api.nvim_buf_is_valid(buf) then pcall(vim.api.nvim_buf_delete, buf, {force = true}) end
  if active.temp then vim.fn.delete(active.temp, "rf"); active.temp = nil end
end

function M.stop()
  if not session then return end
  local active = session
  session = nil
  active.stop()
  close_terminal(active)
  redraw()
end

function M.toggle()
  if session then M.stop() else M.open("terminal") end
end

function M.refresh()
  if session then session.refresh() end
end

local function reload(active)
  if active.job then pcall(vim.fn.chansend, active.job, "\27[15~") end
end

local function terminal(active)
  if active.buf and vim.api.nvim_buf_is_valid(active.buf) then return true end
  active.temp = vim.fn.tempname()
  if vim.fn.mkdir(active.temp, "p", 448) == 0 then return false, "Could not create the preview's temporary folder." end
  local action = "'F5' = '() => pager.gotoURL(getenv(\"NVIMWIZ_PREVIEW_URL\"), {replace: buffer, contentType: \"text/html\"})'"
  vim.fn.writefile({"[page]", action, "[line]", action, "[select]", action}, active.temp .. "/config.toml")
  local editing = vim.api.nvim_get_current_win()
  vim.cmd("botright vsplit")
  active.win = vim.api.nvim_get_current_win()
  active.buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_win_set_buf(active.win, active.buf)
  vim.bo[active.buf].bufhidden = "wipe"
  vim.bo[active.buf].swapfile = false
  vim.wo[active.win].number = false
  vim.wo[active.win].relativenumber = false
  vim.wo[active.win].signcolumn = "no"
  local argv = {"cha", "-C", active.temp .. "/config.toml", "-o", "buffer.scripting=false", "-o", "buffer.images=false", "-o", "buffer.history=false", "-o", "display.minimum-contrast=0", active.url}
  active.job = vim.fn.jobstart(argv, {
    term = true,
    env = {COLORTERM = "truecolor", NVIMWIZ_PREVIEW_URL = active.url},
    on_exit = function(_, code)
      vim.schedule(function()
        if session ~= active or not active.job then return end
        local detail = ""
        if code ~= 0 and active.buf and vim.api.nvim_buf_is_valid(active.buf) then
          local lines = vim.api.nvim_buf_get_lines(active.buf, 0, -1, false)
          detail = table.concat(lines, "\n"):gsub("%s+$", "")
        end
        if active.browser then close_terminal(active) else M.stop() end
        if code ~= 0 then notify("Chawan exited (" .. code .. "). " .. detail, vim.log.levels.WARN) end
      end)
    end,
  })
  if active.job <= 0 then close_terminal(active); return false, "Could not start Chawan." end
  vim.keymap.set("t", "<Esc><Esc>", "<C-\\><C-n>", {buffer = active.buf, desc = "Leave preview navigation"})
  vim.keymap.set("n", "q", function()
    if active.browser then close_terminal(active) else M.stop() end
  end, {buffer = active.buf, desc = "Close HTML preview pane"})
  vim.api.nvim_set_current_win(editing)
  return true
end

function M.open(mode)
  mode = mode or "terminal"
  if mode == "stop" then M.stop(); return end
  if mode == "refresh" then M.refresh(); return end
  if mode ~= "terminal" and mode ~= "browser" then notify("Use :GoLive, :GoLive browser, or :StopLive.", vim.log.levels.WARN); return end
  local buf = vim.api.nvim_get_current_buf()
  local file = vim.api.nvim_buf_get_name(buf)
  if session and (buf == session.buf or not M.is_html(buf)) then file = session.source
  elseif not M.is_html(buf) then notify("Open an HTML file first. For an HTML log, use :set filetype=html.", vim.log.levels.WARN); return end
  local source = uv.fs_realpath(file)
  if not source then notify("Save the HTML file before opening its preview.", vim.log.levels.WARN); return end
  if mode == "terminal" and vim.fn.executable("cha") ~= 1 then
    vim.ui.select({"Open in web browser", "Cancel"}, {prompt = "Terminal preview needs Chawan (cha). On macOS: brew install chawan"}, function(choice)
      if choice == "Open in web browser" and vim.api.nvim_buf_is_valid(buf) then
        vim.api.nvim_buf_call(buf, function() M.open("browser") end)
      end
    end)
    return
  end
  if session and session.source ~= source then M.stop() end
  if not session then
    local active, err
    active, err = server.start(source, function() if session == active then reload(active) end end)
    if not active then notify(err, vim.log.levels.ERROR); return end
    session = active
    if vim.bo[buf].modified then notify("Preview shows the saved file. Save your changes to refresh it.") end
  end
  local active = session
  if mode == "browser" then
    local ok, process, err = pcall(vim.ui.open, active.url)
    if not ok or not process then
      if not active.job then M.stop() end
      notify("Could not open your browser: " .. tostring(err or process), vim.log.levels.ERROR)
      return
    end
    active.browser = true
    notify("Browser preview is running. Save to refresh; :StopLive stops it.")
  else
    local ok, err = terminal(active)
    if not ok then
      if not active.browser then M.stop() end
      notify(err, vim.log.levels.ERROR)
      return
    end
  end
  redraw()
end

function M.setup()
  vim.api.nvim_create_user_command("GoLive", function(args) M.open(args.args ~= "" and args.args or "terminal") end, {
    nargs = "?", complete = function() return {"terminal", "browser", "refresh", "stop"} end,
    desc = "Preview saved HTML in a terminal pane or browser",
  })
  vim.api.nvim_create_user_command("StopLive", M.stop, {desc = "Stop HTML preview"})
  vim.keymap.set("n", "<leader>hp", M.toggle, {desc = "Go Live: HTML preview"})
  vim.keymap.set("n", "<leader>hb", function() M.open("browser") end, {desc = "HTML preview in browser"})
  vim.keymap.set("n", "<leader>hs", M.stop, {desc = "Stop HTML preview"})
  local group = vim.api.nvim_create_augroup("NvimwizHTMLPreview", {clear = true})
  vim.api.nvim_create_autocmd("BufWritePost", {group = group, callback = function(args)
    if session then
      local path = uv.fs_realpath(args.file)
      if path and server.contains(session.root, path) then session.refresh() end
    end
  end})
  vim.api.nvim_create_autocmd({"BufWipeout", "WinClosed"}, {group = group, callback = function(args)
    local active = session
    if not active then return end
    local closed = args.event == "BufWipeout" and args.buf == active.buf or args.event == "WinClosed" and tonumber(args.match) == active.win
    if closed then
      vim.schedule(function()
        if session ~= active then return end
        if active.browser then close_terminal(active) else M.stop() end
      end)
    end
  end})
  vim.api.nvim_create_autocmd("VimLeavePre", {group = group, callback = M.stop})
end

return M
