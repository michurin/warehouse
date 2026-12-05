# Το πρόβλημα

-σ -> -ς

# Solution

```
git clone https://github.com/bataak/dictionaries-hunspell.git
cd dictionaries-hunspell
cp dictionaries/el/index.aff el.aff
cp dictionaries/el/index.dic el.dic
nvim -u NONE +'mkspell! ~/.local/share/nvim-12/site/spell/el ./el.dic' +q
```

(check path to your dictionaries)

# Appendix: use this dictionary from command line

```
sudo cp el.aff el.dic /usr/share/hunspell/
```

Examples of usage:

```
echo 'εγω' | hunspell -d el -a
@(#) International Ispell Version 3.2.06 (but really Hunspell 1.7.6)
& εγω 1 0: εγώ
```

```
echo 'κόσμοσ' | hunspell -d el -a | sed -n 's/^& [^:]*: //p' | tr ',' '\n' | sed 's/^ //'
κόσμος
κόσμο
κόσμοι
κόσμου
κόσμον
κόσμο σ
```
