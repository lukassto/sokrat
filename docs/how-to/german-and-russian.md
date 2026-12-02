# How do I sort German and Russian lists?

The defaults already handle both. This page shows what the order looks like and how to change it.

## What is the default order?

Every entry gets a sort key from its short form: the fold table replaces letters, then the key is lower-cased and compared by Unicode code point. In the default table `Ä` `Ö` `Ü` sort like `A` `O` `U`, `ß` like `ss`, and Cyrillic `Ё` like `Е`. Cyrillic letters come after all Latin letters, because they have higher code points.

Input:

```latex
\begin{acronym}
	\acro{zoll}[Zoll]{Zollverein}
	\acro{aerzte}[Ärzte]{Ärzteverband}
	\acro{oepnv}[ÖPNV]{Öffentlicher Personennahverkehr}
	\acro{ofen}[Ofen]{Ofenbauverband}
	\acro{ueb}[Übung]{Übungsleiterverband}
	\acro{un}[UN]{Vereinte Nationen}
	\acro{oon}[ООН]{Организация Объединённых Наций}
	\acro{es}[ЕС]{Европейский союз}
	\acro{yozh}[Ёж]{Ёжик}
	\acro{eaes}[ЕАЭС]{Евразийский экономический союз}
\end{acronym}
```

After `sokrat sort`:

```latex
\begin{acronym}[Ärzte]
	\acro{aerzte}[Ärzte]{Ärzteverband}
	\acro{ofen}[Ofen]{Ofenbauverband}
	\acro{oepnv}[ÖPNV]{Öffentlicher Personennahverkehr}
	\acro{ueb}[Übung]{Übungsleiterverband}
	\acro{un}[UN]{Vereinte Nationen}
	\acro{zoll}[Zoll]{Zollverein}
	\acro{eaes}[ЕАЭС]{Евразийский экономический союз}
	\acro{yozh}[Ёж]{Ёжик}
	\acro{es}[ЕС]{Европейский союз}
	\acro{oon}[ООН]{Организация Объединённых Наций}
\end{acronym}
```

`ÖPNV` sits between `Ofen` and `Übung`, `Ёж` between `ЕАЭС` and `ЕС`. The text of the entries is unchanged, only their order.

## How do I get phone book order (ä as ae)?

DIN 5007 has two German orders. The default is the dictionary order. For the phone book order replace the entries in `[sort.fold]`:

```toml
[sort.fold]
"ä" = "ae"
"ö" = "oe"
"ü" = "ue"
```

With it `Ärzte` sorts before `Aez` (as `aerzte` before `aez`), with the default it sorts after `Af`.

## How do I put umlauts after z?

Map the letters to themselves. Their code points are above `z`, so they sort at the end:

```toml
[sort.fold]
"ä" = "ä"
"ö" = "ö"
```

Entries `Ale`, `Zug`, `Ärlig`, `Öl` then come out in this order. The order among the umlauts is the one of the code points, which suits Swedish only partly, because there `å` is expected before `ä`.

## How do I add another language?

Add the letters to `[sort.fold]`. The table is merged with the defaults, so you only list the new ones:

```toml
[sort.fold]
"ñ" = "n"
"å" = "a"
"ø" = "o"
```

A key can also be a LaTeX spelling, for example `'\"a' = "a"` (a literal string, so the backslash stays). The defaults contain the spellings `\"a`, `\"o`, `\"u` and `\ss`.

## How do I get German messages?

`sokrat --lang de check`, `SOKRAT_LANG=de`, or `language = "de"` in the config. See [Messages and languages](../reference/messages-and-languages.md).
