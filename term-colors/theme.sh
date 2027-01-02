#!/bin/sh
# My favorite scheme; xterm

printf '\e]4;0;#000000;1;#9e1828;2;#aece92;3;#968a38;4;#414171;5;#963c59;6;#418179;7;#bebebe\e\\'
printf '\e]4;8;#666666;9;#cf6171;10;#c5f779;11;#fff796;12;#4186be;13;#cf9ebe;14;#71bebe;15;#ffffff;\e\\'
printf '\e]6;0;0\e\\' # use bold front for bold
printf '\e]6;1;0\e\\' # underscore
printf '\e]6;2;0\e\\' # blinking
printf '\e]6;3;0\e\\' # reverse
printf '\e]6;4;0\e\\' # italic
printf '\e]10;#bebebe\e\\' # foreground
printf '\e]11;#000000\e\\' # backround
printf '\e]12;#bebebe\e\\' # text cursor
printf '\e]13;#ffffff\e\\' # mouse inner color
printf '\e]14;#000000\e\\' # mouse outer color
printf '\e]17;#444444\e\\' # selected text
printf '\e]50;JetBrains Mono:style=Regular:size=22\e\\'
