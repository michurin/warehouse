syntax region xBashJsonHeredoc
      \ start=/{/
      \ end=/}/
      \ contained
      \ containedin=shHereDoc
      \ contains=xBashJsonKey,xBashJsonPunctuation
      \ keepend

syntax region xBashJsonRegin
      \ start=/{/
      \ end=/}/
      \ contained
      \ containedin=shSingleQuote
      \ contains=xBashJsonKey,xBashJsonPunctuation
      \ keepend

syntax match xBashJsonKey /"\%([^"\\]\|\\.\)*"\ze:/ contained
syntax match xBashJsonPunctuation /[{},:\[\]]/ contained

syntax match xBashSqlComment /--.*/ contained containedin=shHereDoc
syntax region xBashSqlCommentBlock start=/\/\*/ end=/\*\// contained containedin=shHereDoc
" Don't let // comments consume the closing quote of a Bash string.
syntax match xBashCppComment /\/\/[^'"`]*/ contained containedin=shHereDoc
syntax match xBashBashComment /#.*/ contained containedin=shHereDoc

highlight xBashJsonKey ctermfg=green guifg=green
highlight xBashJsonPunctuation ctermfg=lightgreen guifg=lightgreen
highlight xBashSqlComment ctermfg=red guifg=red
highlight xBashSqlCommentBlock ctermfg=red guifg=red
highlight xBashCppComment ctermfg=lightgreen guifg=lightgreen
highlight xBashBashComment ctermfg=lightgreen guifg=lightgreen
