local M = {}

function M.act()
  local word = vim.fn.expand('<cword>')
  local suggestions = vim.fn.spellsuggest(word)

  if #suggestions == 0 then
    print('no suggestions')
    return
  end

  vim.ui.select(vim.tbl_map(function(w) return " " .. w end, suggestions), {
    prompt = word,
  }, function(choice)
    if choice then
      vim.cmd('normal! ciw' .. choice:sub(2))
    end
  end)
end

M.opts = { desc = 'Spell suggestions with select UI' }

return M
