local M = {}
local uv = vim.uv or vim.loop
local client_script = [[
(() => {
  const revision = new URL(document.currentScript.src).searchParams.get('v');
  const updates = new EventSource('/__nvimwiz/events');
  updates.onmessage = event => { if (event.data !== revision) location.reload(); };
  window.addEventListener('beforeunload', () => updates.close());
})();
]]
local injection = '\n<script src="/__nvimwiz/preview.js?v=%d"></script>\n'
local mime = {
  html = "text/html; charset=utf-8", htm = "text/html; charset=utf-8",
  css = "text/css; charset=utf-8", js = "text/javascript; charset=utf-8",
  mjs = "text/javascript; charset=utf-8", json = "application/json",
  png = "image/png", jpg = "image/jpeg", jpeg = "image/jpeg", gif = "image/gif",
  svg = "image/svg+xml", ico = "image/x-icon", webp = "image/webp",
  woff = "font/woff", woff2 = "font/woff2", ttf = "font/ttf",
}

function M.contains(root, path)
  local prefix = root == "/" and root or root .. "/"
  return path == root or path:sub(1, #prefix) == prefix
end

function M.encode(path)
  return (path:gsub("([^%w%-%._~/])", function(char) return string.format("%%%02X", char:byte()) end))
end

function M.start(file, changed)
  local source = uv.fs_realpath(file)
  local stat = source and uv.fs_stat(source)
  if not stat or stat.type ~= "file" then return nil, "Save the HTML file before opening its preview." end
  local root = vim.fs.dirname(source)
  local state = {root = root, source = source, clients = {}, stopped = false, revision = 0}
  local function close(client)
    local entry = state.clients[client]
    if not entry then return end
    state.clients[client] = nil
    if entry.timer and not entry.timer:is_closing() then entry.timer:stop(); entry.timer:close() end
    if entry.fd then uv.fs_close(entry.fd); entry.fd = nil end
    if not client:is_closing() then client:read_stop(); client:close() end
  end
  local function write(client, data, callback)
    if not state.clients[client] or client:is_closing() then return end
    local ok, pending = pcall(client.write, client, data, function(err)
      if err then close(client) elseif callback then callback() end
    end)
    if not ok or not pending then close(client) end
  end
  local function response(client, status, body, content_type)
    local labels = {[200] = "OK", [400] = "Bad Request", [403] = "Forbidden", [404] = "Not Found", [405] = "Method Not Allowed", [431] = "Request Header Fields Too Large"}
    local headers = string.format("HTTP/1.1 %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nConnection: close\r\n\r\n", status, labels[status], content_type or "text/plain; charset=utf-8", #body)
    write(client, headers .. (state.clients[client].head and "" or body), function() close(client) end)
  end
  local function serve(client, path, head)
    uv.fs_open(path, "r", 0, function(err, fd)
      if not state.clients[client] then if fd then uv.fs_close(fd) end; return end
      if err or not fd then response(client, 404, "File not found"); return end
      state.clients[client].fd = fd
      uv.fs_fstat(fd, function(stat_err, stat)
        if not state.clients[client] then return end
        if stat_err or not stat or stat.type ~= "file" then response(client, 404, "File not found"); return end
        local ext = path:match("%.([^%.]+)$")
        local kind = path == source and mime.html or mime[(ext or ""):lower()] or "application/octet-stream"
        local tail = kind == mime.html and injection:format(state.revision) or ""
        local headers = string.format("HTTP/1.1 200 OK\r\nContent-Type: %s\r\nContent-Length: %d\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nConnection: close\r\n\r\n", kind, stat.size + #tail)
        local offset = 0
        local function next_chunk()
          if not state.clients[client] then return end
          if offset >= stat.size then
            if tail == "" then close(client) else write(client, tail, function() close(client) end) end
            return
          end
          uv.fs_read(fd, math.min(65536, stat.size - offset), offset, function(read_err, data)
            if not state.clients[client] then return end
            if read_err or not data or #data == 0 then close(client); return end
            offset = offset + #data
            write(client, data, next_chunk)
          end)
        end
        write(client, headers, head and function() close(client) end or next_chunk)
      end)
    end)
  end
  local function handle(client, request)
    local method, target, version = request:match("^(%u+) ([^%s]+) (HTTP/1%.[01])\r?\n")
    if not method or not version then response(client, 400, "Invalid request"); return end
    state.clients[client].head = method == "HEAD"
    if method ~= "GET" and method ~= "HEAD" then response(client, 405, "Use GET or HEAD"); return end
    local host = request:match("\r?\n[Hh][Oo][Ss][Tt]:%s*([^\r\n]+)")
    if not host or vim.trim(host) ~= "127.0.0.1:" .. state.port then response(client, 403, "Local preview only"); return end
    local path = target:match("^[^?]*")
    if path == "/__nvimwiz/preview.js" then response(client, 200, client_script, "text/javascript; charset=utf-8"); return end
    if path == "/__nvimwiz/events" and method == "GET" then
      state.clients[client].events = true
      write(client, "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nCache-Control: no-store\r\nConnection: keep-alive\r\n\r\ndata: " .. state.revision .. "\n\n")
      return
    end
    path = path:gsub("%%(%x%x)", function(hex) return string.char(tonumber(hex, 16)) end)
    if path:sub(1, 1) ~= "/" or path:find("\0", 1, true) or path:find("\\", 1, true) then response(client, 400, "Invalid path"); return end
    if path == "/" then path = "/" .. vim.fs.basename(source) end
    local resolved = uv.fs_realpath(root .. path)
    if not resolved or not M.contains(root, resolved) then response(client, 404, "File not found"); return end
    serve(client, resolved, method == "HEAD")
  end
  state.listener = uv.new_tcp()
  local ok, err = state.listener:bind("127.0.0.1", 0)
  if not ok then state.listener:close(); return nil, err end
  state.port = state.listener:getsockname().port
  state.url = "http://127.0.0.1:" .. state.port .. "/" .. M.encode(vim.fs.basename(source))
  state.timer = uv.new_timer()
  function state.refresh()
    if state.stopped then return end
    state.timer:stop()
    state.timer:start(150, 0, vim.schedule_wrap(function()
      if state.stopped then return end
      state.revision = state.revision + 1
      for client, entry in pairs(state.clients) do
        if entry.events then write(client, "data: " .. state.revision .. "\n\n") end
      end
      if changed then changed() end
    end))
  end
  function state.stop()
    if state.stopped then return end
    state.stopped = true
    for client in pairs(state.clients) do close(client) end
    for _, resource in pairs({state.timer, state.watcher, state.listener, state.poll}) do
      if resource and not resource:is_closing() then resource:close() end
    end
  end
  ok, err = state.listener:listen(32, function(accept_err)
    if accept_err or state.stopped then return end
    local client = uv.new_tcp()
    if not state.listener:accept(client) then client:close(); return end
    local timer = uv.new_timer()
    state.clients[client] = {timer = timer}
    timer:start(5000, 0, function() close(client) end)
    local request, handled = "", false
    client:read_start(function(read_err, data)
      if read_err or not data then close(client); return end
      if handled then return end
      request = request .. data
      if #request > 8192 then handled = true; response(client, 431, "Request too large"); return end
      if request:find("\r\n\r\n", 1, true) or request:find("\n\n", 1, true) then
        handled = true
        timer:stop()
        handle(client, request)
      end
    end)
  end)
  if not ok then state.stop(); return nil, err end
  state.watcher = uv.new_fs_event()
  local watch_ok = state.watcher:start(root, {recursive = vim.fn.has("macunix") == 1}, function(watch_err, name)
    if watch_err then return end
    local ext = (name or ""):match("%.([^%.]+)$")
    if not name or name == vim.fs.basename(source) or mime[(ext or ""):lower()] then state.refresh() end
  end)
  if not watch_ok then state.watcher:close(); state.watcher = nil end
  state.poll = uv.new_fs_poll()
  local poll_ok = state.poll:start(source, 1000, function(poll_err)
    if not poll_err then state.refresh() end
  end)
  if not poll_ok then state.poll:close(); state.poll = nil end
  return state
end

return M
