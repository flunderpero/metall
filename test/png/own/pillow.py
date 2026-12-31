from PIL import Image, ImageCms, PngImagePlugin

image = Image.open("chrome.png").convert("RGB").resize((80, 50))
texts = PngImagePlugin.PngInfo()
texts.add_text("Title", "Größe")
texts.add_text("Author", "Ελένη")
texts.add_text("Description", "one sentence, many times. " * 20, zip=True)
texts.add_itxt("Comment", "日本語 " * 20, "ja", "コメント", zip=True)
texts.add_itxt("XML:com.adobe.xmp", "<x:xmpmeta xmlns:x='adobe:ns:meta/'/>")
exif = Image.Exif()
exif[0x0112] = 6
profile = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
image.save("pillow.png", pnginfo=texts, exif=exif, icc_profile=profile, dpi=(144, 144))
image.quantize(12).save("pillow-palette.png", bits=4, optimize=True)
