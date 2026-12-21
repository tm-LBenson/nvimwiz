local M = {}

function M.spec()
	return {
		{
			"nvim-lualine/lualine.nvim",
			dependencies = { "nvim-tree/nvim-web-devicons" },
			config = function()
				local options = { options = { theme = "auto", section_separators = "", component_separators = "" } }
				local modules = require("nvimwiz.generated.config").modules or {}
				if vim.tbl_contains(modules, "nvimwiz.modules.extras.html_preview") then
					local preview = require("nvimwiz.modules.extras.html_preview")
					options.sections = { lualine_x = {
						{ preview.label, cond = function() return preview.state() ~= nil or preview.is_html() end,
							on_click = function(_, button)
								vim.schedule(function() if button == "r" then preview.open("browser") else preview.toggle() end end)
							end },
						"encoding", "fileformat", "filetype",
					} }
				end
				require("lualine").setup(options)
			end,
		},
	}
end

return M
