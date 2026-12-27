local M = {}

function M.setup(fallbackDisplay) -- make vim.ui.open works
  -- TODO check vim.uv.os_uname().sysname == 'Linux'
  if not vim.env.DISPLAY or vim.env.DISPLAY == '' then
    vim.env.DISPLAY = fallbackDisplay
  end
end

return M
