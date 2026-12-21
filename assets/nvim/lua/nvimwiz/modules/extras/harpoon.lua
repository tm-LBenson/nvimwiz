local M = {}

function M.spec()
  return {{
    "ThePrimeagen/harpoon",
    branch = "harpoon2",
    dependencies = {"nvim-lua/plenary.nvim"},
    config = function()
      local harpoon = require("harpoon")
      harpoon:setup({})
      vim.keymap.set("n", "<leader>ha", function() harpoon:list():add() end, {desc = "Harpoon: add file"})
      vim.keymap.set("n", "<leader>hm", function() harpoon.ui:toggle_quick_menu(harpoon:list()) end, {desc = "Harpoon: menu"})
      for index = 1, 4 do
        local slot = index
        vim.keymap.set("n", "<leader>h" .. slot, function() harpoon:list():select(slot) end, {desc = "Harpoon: file " .. slot})
      end
    end,
  }}
end

return M
