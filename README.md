# chiken

[![Go](https://github.com/kotaoue/chiken/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/kotaoue/chiken/actions/workflows/test.yml)
[![codecov](https://codecov.io/gh/kotaoue/chiken/branch/main/graph/badge.svg)](https://codecov.io/gh/kotaoue/chiken)
[![Go Report Card](https://goreportcard.com/badge/github.com/kotaoue/chiken)](https://goreportcard.com/report/github.com/kotaoue/chiken)
[![License](https://img.shields.io/github/license/kotaoue/chiken)](https://github.com/kotaoue/chiken/blob/main/LICENSE)

The icon of kotaoue

## Usage

```shell
# basic
go run .

# walk style
go run . -s=walk
```

## Args Example

|image|args|theme|style|
|---|---|---|---|
|![white](img/white.png)||white|basic|
|![white_walk](img/white_walk.png)|-s=walk|white|walk|
|![white_wide](img/white_wide.png)|-s=wide|white|wide|
|![white_tiptoe](img/white_tiptoe.png)|-s=tiptoe|white|tiptoe|
|![white_jump](img/white_jump.png)|-s=jump|white|jump|
|![white_sleep](img/white_sleep.png)|-s=sleep|white|sleep|
|![white_deepSleep](img/white_deepSleep.png)|-s=deepSleep|white|deepSleep|
|![white_wake](img/white_wake.png)|-s=wake|white|wake|
|![white_basic-walk](img/white_basic-walk.gif)|-f=gif -s=basic-walk|white|basic-walk|
|![white_basic-walk_delay16](img/white_basic-walk_delay16.gif)|-f=gif -s=basic-walk -d=16|white|basic-walk|
|![white_basic-tiptoe_delay16](img/white_basic-tiptoe_delay16.gif)|-f=gif -s=basic-tiptoe|white|basic-tiptoe|
|![white_basic-jump_delay16](img/white_basic-jump_delay16.gif)|-f=gif -s=basic-jump|white|basic-jump|
|![panda](img/panda.png)|-t=panda|panda|basic|
|![brown](img/brown.png)|-t=brown|brown|basic|
|![brownBlack](img/brownBlack.png)|-t=brownBlack|brownBlack|basic|
|![black](img/black.png)|-t=black|black|basic|
|![yellow](img/yellow.png)|-t=yellow|yellow|basic|
|![green](img/green.png)|-t=green|green|basic|
|![mossGreen](img/mossGreen.png)|-t=mossGreen|mossGreen|basic|
|![lightBlue](img/lightBlue.png)|-t=lightBlue|lightBlue|basic|
|![blue](img/blue.png)|-t=blue|blue|basic|
|![bluePurple](img/bluePurple.png)|-t=bluePurple|bluePurple|basic|
|![purple](img/purple.png)|-t=purple|purple|basic|
|![pinkPurple](img/pinkPurple.png)|-t=pinkPurple|pinkPurple|basic|
|![pink](img/pink.png)|-t=pink|pink|basic|
|![red](img/red.png)|-t=red|red|basic|
|![orange](img/orange.png)|-t=orange|orange|basic|
|![gray](img/gray.png)|-t=gray|gray|basic|
|![player2](img/player2.png)|-t=player2|player2|basic|
|![player3](img/player3.png)|-t=player3|player3|basic|
|![player4](img/player4.png)|-t=player4|player4|basic|
|![player5](img/player5.png)|-t=player5|player5|basic|
|![vivid](img/vivid.png)|-t=vivid|vivid|basic|
|![random](img/random.png)|-t=random|random|basic|
|![random1](img/random1.png)|-t=random -n=random1|random|basic|
|![random2](img/random2.png)|-t=random -n=random2|random|basic|
|![white-player2-player3-player4](img/white-player2-player3-player4.gif)|-f=gif -t=white-player2-player3-player4|white-player2-player3-player4|basic|
|![party1](img/party1.png)|-t=party1|party1|basic|
|![party8](img/party8.gif)|-f=gif -t=party8|party8|basic|
|![party16](img/party16.gif)|-f=gif -t=party16|party16|basic|
|![party32](img/party32.gif)|-f=gif -t=party32|party32|basic|
|![party32_basic-tiptoe](img/party32_basic-tiptoe.gif)|-f=gif -t=party32 -s=basic-tiptoe|party32|basic-tiptoe|
|![white_ffffff](img/white_ffffff.png)|-b=#ffffff|white|basic|
|![white_2](img/white_2.png)|-m=2|white|basic|
|![white_basic-tiptoe-basic-tiptoe-basic-jump_3_delay64](img/white_basic-tiptoe-basic-tiptoe-basic-jump_3_delay64.gif)|-f=gif -s=basic-tiptoe-basic-tiptoe-basic-jump -d=64 -m=3|white|basic-tiptoe-basic-tiptoe-basic-jump|

## With Effect

|image|args|theme|style|effect|size|background|
|---|---|---|---|---|---|---|
|![white_negative](img/white_negative.png)|-e=negative|white|basic|negative|32*32|transparent|
|![white_grayscale](img/white_grayscale.png)|-e=grayscale|white|basic|grayscale|32*32|transparent|
|![white_negative-grayscale](img/white_negative-grayscale.png)|-e=negative-grayscale|white|basic|negative-grayscale|32*32|transparent|
|![white_rotateClockwise](img/white_rotateClockwise.png)|-e=rotateClockwise|white|basic|rotateClockwise|32*32|transparent|
|![white_rotateCounterClockwise](img/white_rotateCounterClockwise.png)|-e=rotateCounterClockwise|white|basic|rotateCounterClockwise|32*32|transparent|
|![white_rightLoop1](img/white_rightLoop1.gif)|-f=gif -e=rightLoop1|white|basic|rightLoop1|32*32|transparent|
|![white_rightLoop4](img/white_rightLoop4.gif)|-f=gif -e=rightLoop4|white|basic|rightLoop4|32*32|transparent|
|![white_leftLoop1](img/white_leftLoop1.gif)|-f=gif -e=leftLoop1|white|basic|leftLoop1|32*32|transparent|
|![white_upLoop1](img/white_upLoop1.gif)|-f=gif -e=upLoop1|white|basic|upLoop1|32*32|transparent|
|![white_downLoop1](img/white_downLoop1.gif)|-f=gif -e=downLoop1|white|basic|downLoop1|32*32|transparent|
|![white_mirror](img/white_mirror.png)|-e=mirror|white|basic|mirror|32*32|transparent|

### With Text

|image|args|text (-T)|text-color (-c)|font-size (--text-font-size)|font (--text-font)|
|---|---|---|---|---|---|
|![text_example](img/text_example.png)|-b=#1a1a1a -m=4 -n=text_example -T=chiken -c=#ff0080|chiken|#ff0080|(default)|(default)|
|![text_example_red](img/text_example_red.png)|-b=#1a1a1a -m=4 -n=text_example_red -T=chiken -c=#ff0000|chiken|#ff0000|(default)|(default)|
|![text_example_white](img/text_example_white.png)|-b=#000000 -m=4 -n=text_example_white -T=kotaoue|kotaoue|(default: #ffffff)|(default)|(default)|
|![text_fs13](img/text_fs13.png)|-b=#1a1a1a -m=4 -n=text_fs13 -T=chiken -c=#ff0080 --text-font-size=13|chiken|#ff0080|13|(default)|
|![text_fs20](img/text_fs20.png)|-b=#1a1a1a -m=4 -n=text_fs20 -T=chiken -c=#ff0080 --text-font-size=20|chiken|#ff0080|20|(default)|
|![text_fs32](img/text_fs32.png)|-b=#1a1a1a -m=4 -n=text_fs32 -T=chiken -c=#ff0080 --text-font-size=32|chiken|#ff0080|32|(default)|
|![text_font_bold](img/text_font_bold.png)|-b=#1a1a1a -m=4 -n=text_font_bold -T=chiken -c=#ff0080 --text-font-size=20 --text-font=bold|chiken|#ff0080|20|bold|
|![text_font_italic](img/text_font_italic.png)|-b=#1a1a1a -m=4 -n=text_font_italic -T=chiken -c=#ff0080 --text-font-size=20 --text-font=italic|chiken|#ff0080|20|italic|
|![text_font_mono](img/text_font_mono.png)|-b=#1a1a1a -m=4 -n=text_font_mono -T=chiken -c=#ff0080 --text-font-size=20 --text-font=mono|chiken|#ff0080|20|mono|
|![text_font_small-caps](img/text_font_small-caps.png)|-b=#1a1a1a -m=4 -n=text_font_small-caps -T=chiken -c=#ff0080 --text-font-size=20 --text-font=small-caps|chiken|#ff0080|20|small-caps|

### With Balloon

|image|args|text (-T)|balloon-line-color (--balloon-line-color)|balloon-bg-color (--balloon-bg-color)|
|---|---|---|---|---|
|![balloon_example](img/balloon_example.png)|-b=#1a1a1a -m=4 -n=balloon_example -T=Hello! -B|Hello!|(default: #000000)|(default: #ffffff)|
|![balloon_custom](img/balloon_custom.png)|-b=#1a1a1a -m=4 -n=balloon_custom -T=chiken -B --balloon-line-color=#ff0080 --balloon-bg-color=#fff0f8|chiken|#ff0080|#fff0f8|
|![balloon_fs20](img/balloon_fs20.png)|-b=#1a1a1a -m=4 -n=balloon_fs20 -T=chiken -B --text-font-size=20|chiken|(default: #000000)|(default: #ffffff)|
|![balloon_brown](img/balloon_brown.png)|-t=brown -b=#1a1a1a -m=4 -n=balloon_brown -T=Cock-a-doodle-doo -B|Cock-a-doodle-doo|(default: #000000)|(default: #ffffff)|

### With Balloon (typing GIF)

With `-f=gif`, the text in the balloon is typed one character at a time.
`--text-delay` sets the time per character in 1/100 seconds (default: 10). `0` shows the whole text at once.

|image|args|text (-T)|delay (-d)|text-delay (--text-delay)|
|---|---|---|---|---|
|![balloon_typing](img/balloon_typing.gif)|-f=gif -s=basic-tiptoe-basic-tiptoe-basic-jump -b=#1a1a1a -d=64 -m=4 -n=balloon_typing -T="Cock a doodle doo!" -B|Cock a doodle doo!|64|(default: 10)|
