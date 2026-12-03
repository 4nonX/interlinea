# Writes scan.pdf: two A4 pages that are pictures of text, as a scanner
# writes them (one greyscale JPEG a page, 200 dpi), for the tests of the
# text recognition. Run from the repository's root with Pillow:
#
#   python3 internal/ocr/testdata/make-scan.py
from PIL import Image, ImageDraw, ImageFont

DPI = 200
W, H = int(8.27 * DPI), int(11.69 * DPI)
FONT = "typeset/fonts/NotoSans-Regular.ttf"
BOLD = "typeset/fonts/NotoSans-Bold.ttf"


def pt(size):
    return round(size * DPI / 72)


def page(blocks):
    img = Image.new("L", (W, H), 255)
    d = ImageDraw.Draw(img)
    y = pt(72)
    for font, size, lines in blocks:
        f = ImageFont.truetype(font, pt(size))
        for line in lines:
            d.text((pt(72), y), line, font=f, fill=0)
            y += pt(size * 1.4)
        y += pt(size)
    return img


one = page([
    (BOLD, 18, ["Mietvertrag über Wohnräume"]),
    (FONT, 12, [
        "Zwischen Frau Anna Hofmann und Herrn Jonas Weber wird",
        "folgender Mietvertrag geschlossen. Die Wohnung liegt im Ober-",
        "geschoss und besteht aus drei Zimmern, Küche und Bad.",
    ]),
    (FONT, 12, ["Die Miete beträgt 950 Euro im Monat."]),
])
two = page([
    (BOLD, 18, ["Terms of payment"]),
    (FONT, 12, ["The rent is due on the third working day of each month."]),
])
one.save("internal/ocr/testdata/scan.pdf", "PDF", resolution=DPI, save_all=True, append_images=[two], quality=60)
