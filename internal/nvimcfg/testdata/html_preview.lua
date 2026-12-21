vim.opt.rtp:prepend(assert(arg[1]))
local root = assert(arg[2])
local uv = vim.uv
local server = require("nvimwiz.preview_server")
local folder = root .. "/pages"
vim.fn.mkdir(folder .. "/styles", "p")
local source = folder .. "/log #1 % café.html"
local html = '<html><body><p style="color:red">FAILED</p></body></html>'
vim.fn.writefile({html}, source)
vim.fn.writefile({"body {color: green}"}, folder .. "/styles/colors.css")
vim.fn.writefile({"private"}, root .. "/private.txt")
uv.fs_symlink(root .. "/private.txt", folder .. "/outside.txt")
local large = string.rep("0123456789", 20000)
vim.fn.writefile({large}, folder .. "/large.txt", "b")
local updates = 0
local active = assert(server.start(source, function() updates = updates + 1 end))

local function request(target, options)
  options = options or {}
  local client = uv.new_tcp()
  local result, done = "", false
  client:connect("127.0.0.1", active.port, function(err)
    assert(not err, err)
    local content = options.raw or (options.method or "GET") .. " " .. target .. " HTTP/1.1\r\nHost: " .. (options.host or "127.0.0.1:" .. active.port) .. "\r\n\r\n"
    client:write(content)
    client:read_start(function(read_err, data)
      assert(not read_err, read_err)
      if data then result = result .. data end
      if not data or options.events and result:find("data: " .. options.events .. "\n", 1, true) then
        done = true
        client:read_stop()
        client:close()
      end
    end)
  end)
  assert(vim.wait(6000, function() return done end, 10), "HTTP request timed out: " .. target)
  return result
end

local function status(target, expected, options)
  local result = request(target, options)
  assert(result:match("^HTTP/1.1 " .. expected), result)
  return result
end

local result = status("/" .. server.encode(vim.fs.basename(source)), 200)
assert(result:find(html, 1, true), "HTML content missing")
assert(result:find('/__nvimwiz/preview.js', 1, true), "reload script missing")
assert(result:find("Content-Type: text/html", 1, true), "HTML content type missing")
status("/", 200)
assert(status("/styles/colors.css", 200):find("color: green", 1, true))
assert(status("/large.txt", 200):match("\r\n\r\n(.*)$") == large, "large response truncated")
assert(status("/large.txt", 200, {method = "HEAD"}):match("\r\n\r\n(.*)$") == "", "HEAD returned a body")
assert(status("/__nvimwiz/preview.js", 200, {method = "HEAD"}):match("\r\n\r\n(.*)$") == "", "script HEAD returned a body")
status("/missing.html", 404)
status("/../private.txt", 404)
status("/%2e%2e/private.txt", 404)
status("/outside.txt", 404)
status("/%00", 400)
status("/%5cprivate.txt", 400)
status("/", 403, {host = "example.com"})
status("/", 405, {method = "POST"})
status("/", 400, {raw = "wrong\r\n\r\n"})
status("/", 431, {raw = string.rep("X", 8200)})
assert(server.contains("/", "/tmp/file"))
assert(not server.contains(folder, folder .. "-other/private.txt"))
local next_revision = active.revision + 1
vim.defer_fn(active.refresh, 100)
local events = request("/__nvimwiz/events", {events = next_revision})
assert(events:find("Content-Type: text/event-stream", 1, true))
assert(updates > 0, "refresh callback missing")
local late_events = request("/__nvimwiz/events", {events = active.revision})
assert(late_events:find("data: " .. active.revision, 1, true), "late browser connection missed an update")
local before_save = updates
vim.fn.writefile({"<p>UPDATED</p>"}, source)
assert(vim.wait(3500, function() return updates > before_save end, 20), "external source changes did not refresh")
assert(status("/", 200):find("UPDATED", 1, true), "saved changes missing")
active.stop()
active.stop()
assert(active.listener:is_closing(), "preview listener leaked")
assert(active.poll:is_closing(), "source polling handle leaked")
local without_watcher = assert(server.start(source))
if without_watcher.watcher then without_watcher.watcher:close(); without_watcher.watcher = nil end
without_watcher.stop()
assert(without_watcher.listener:is_closing(), "listener leaked when directory watching was unavailable")

local preview = require("nvimwiz.modules.extras.html_preview")
preview.setup()
local messages = {}
vim.notify = function(message) table.insert(messages, message) end
vim.cmd("enew")
preview.open()
assert(not preview.state(), "preview accepted a non-HTML buffer")
vim.bo.filetype = "html"
preview.open()
assert(not preview.state(), "preview accepted an unsaved file")
vim.cmd.edit(vim.fn.fnameescape(source))
vim.bo.filetype = "html"
local opened
vim.ui.open = function(url) opened = url; return {} end
preview.open("browser")
assert(opened == preview.state().url, "browser did not receive preview URL")
assert(preview.label() == "Stop preview")
active = preview.state()
vim.cmd("enew")
preview.open("browser")
assert(preview.state() == active and opened == active.url, "active HTML preview was lost from another buffer")
vim.cmd.edit(vim.fn.fnameescape(source))
local original_executable = vim.fn.executable
vim.fn.executable = function(name) return name == "cha" and 0 or original_executable(name) end
local choices = {}
vim.ui.select = function(items, _, callback) choices = items; callback("Cancel") end
preview.open("terminal")
assert(choices[1] == "Open in web browser", "missing Chawan fallback")
assert(preview.state() == active, "cancel stopped an existing browser preview")
preview.stop()
assert(not preview.state() and active.listener:is_closing(), "stop did not clean up browser preview")
vim.ui.select = function(_, _, callback) callback("Open in web browser") end
preview.open()
assert(preview.state() and preview.state().browser, "browser fallback failed")
preview.stop()
vim.ui.open = function() return nil, "test browser unavailable" end
preview.open("browser")
assert(not preview.state(), "failed browser left a server running")
vim.fn.executable = original_executable
preview.stop()
assert(preview.label() == "Go Live")
assert(#messages >= 3, "missing user guidance")
print("HTML preview: HTTP assets, streaming, reload, path boundaries, browser fallback, and cleanup passed")
vim.cmd("qa!")
