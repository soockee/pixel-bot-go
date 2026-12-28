---
title: "Change keys and limits"
summary: "Set the key you cast with and how long Go Fish fishes."
order: 3
---

Open the **Settings** tab. Every change saves at once. Settings are locked while Go Fish is fishing; click **Stop** first.

## Fishing keys

- **Cast key**: click it, then press a spare key: a letter, a number on the top row, F1 to F12, or a mouse side button, without Shift, Ctrl or Alt. The addon puts Fishing on that key for you. After a change, click **Update addon** on the Fishing tab and type `/reload` in the game.
- **Water walking**: to fish while standing on water, choose the buff you use: **Water Walking** (shaman), **Levitate** (priest) or **Elixir of Water Walking**. When the buff is missing or has less than 45 seconds left, the next press of the Cast key renews it instead of fishing, and the press after that fishes again. Cast the buff yourself before you step onto the water. If you cannot renew it (out of Fish Oil, Light Feathers, elixirs or mana), Go Fish keeps fishing without it; type `/bobbermarker` in the game to see why. Any damage takes Water Walking off, so you may drop into the water before it is renewed. After a change, click **Update addon** and type `/reload` in the game.
- **Apply lures**: when your fishing pole has no lure and a lure is in your bags, the next press of the Cast key puts the best one you can use on the pole instead of fishing, and the press after that fishes again. It knows Shiny Bauble, Nightcrawlers, Aquadynamic Fish Lens, Bright Baubles, Flesh Eating Worm and Aquadynamic Fish Attractor. After a change, click **Update addon** and type `/reload` in the game.
- **Buff food**: type the name of a food that makes you Well Fed, exactly as the game shows it, for example `Smoked Sagefish`. When you are not Well Fed and that food is in your bags, the next press of the Cast key eats one. Other food is never touched, and food that does not make you Well Fed is not eaten at all. Your character sits down to eat, and Go Fish waits until you are Well Fed (or the meal ends) before it casts again. Those casts don't count as casts without a bite. If the buff runs out during a cast, you eat at the next cast. After a change, click **Update addon** and type `/reload` in the game.

## Reeling

- **Reel method**: Go Fish right-clicks the bobber by default. To reel with a key instead, choose **Interact key** and pick a spare key next to it; the addon sets it up after an **Update** and `/reload`. If your bobber lands too far away for the key to reach, go back to **Right click**.

## ESP32 board

Live fishing requires an ESP32 board with the [Go Fish firmware](https://github.com/soockee/pixel-bot-go/tree/main/firmware/esp32_ble_probe). Pair **Go Fish ESP32 Probe** in Windows Bluetooth settings, keep its USB cable plugged in, and choose **Auto** under **Input → ESP32 board**. **Set up fishing** does this for you with **Find and test the board**. If Auto doesn't find it, choose its COM port, for example `COM3`. Click **Test** next to it to check the board: it should answer every check over USB, and its test key, and its pointer on firmware that moves the pointer, should reach Windows over Bluetooth. Go Fish catches the test key, so no window gets it; the pointer moves by one pixel and back. Without the board, Go Fish won't start a live run. Dry-run mode still works without it.

Go Fish sends every live key, click and cursor move through the board while the game is in front. It does not send input to a game in the background.

## Scheduled breaks

1. Under **Scheduled breaks**, switch on **Take breaks**. Set the session and break ranges, and pick a spare key as the **Logout key**.
2. Click **Update addon** on the Fishing tab and type `/reload` in the game. The addon makes a **Logout** macro and puts it on that key.
3. Click **Start fishing** while logged in to your character, with the game in front.

Each session and each break gets a new random length. At the end of a break Go Fish presses Enter to log back in and fishes on. Keep the game in front while it switches. If it can't tell where you are within 90 seconds, it gives up. Click **Stop** in Go Fish to end the whole schedule.

## Run

- **Session length**: Go Fish stops at the first cast after this time.
- **Casts without a bite**: Go Fish stops after this many casts in a row without a catch, for example when you have run out of bait or moved away from the water.
- **Pause after a catch**: how long it waits before casting again. **Quick**, the default, casts again within about a second.
- **Cast length**: if nothing bites within this time, it casts again.

## Move the overlay

While Go Fish fishes, a small pill sits over the top of the game and shows what it is doing and how many fish it has caught. If it is in your way, move it:

1. Start the game, so Go Fish has a window to put it on. Don't start fishing.
2. In **Settings**, under **Overlay**, click **Move overlay**. The pill appears over the game with a dashed outline.
3. Drag it where you want it in the game.
4. Click **Done** in Go Fish.

The place stays when you resize the game window. Once you are done, the pill lets every click through to the game again.

All settings with their defaults are listed under [Settings](../reference/settings.md).
