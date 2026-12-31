"""Write the GIF samples of Pillow. Run it in this directory."""

from PIL import Image

page = Image.open("../../png/own/chrome.png").convert("RGB").resize((80, 50))
page.save("pillow.gif", comment="made by Pillow")
page.save("pillow-interlaced.gif", interlace=True)
page.quantize(5).save("pillow-few-colors.gif")

frames = []
for i in range(4):
    frame = Image.new("RGBA", (40, 30), (0, 0, 0, 0))
    frame.paste((255, 40 * i, 0, 255), (8 * i, 5, 8 * i + 12, 20))
    frames.append(frame)
frames[0].save(
    "pillow-animated.gif",
    save_all=True,
    append_images=frames[1:],
    duration=[100, 200, 300, 400],
    loop=2,
    disposal=2,
)
