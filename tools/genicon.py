"""게임 그룹용 아이콘(폴더 + 게임패드)을 그려 assets/game.ico 로 저장합니다. (Pillow 필요)"""
from PIL import Image, ImageDraw

S = 1024  # 슈퍼샘플링 캔버스


def build():
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)

    # --- 폴더 ---
    back = (222, 150, 40, 255)
    front = (255, 196, 64, 255)
    d.rounded_rectangle((70, 190, 520, 420), 60, fill=back)       # 탭
    d.rounded_rectangle((70, 270, 954, 900), 70, fill=back)       # 뒷면
    d.rounded_rectangle((70, 340, 954, 910), 70, fill=front)      # 앞면
    d.rounded_rectangle((70, 340, 954, 400), 30, fill=(255, 214, 110, 255))  # 윗면 하이라이트

    # --- 게임패드 (폴더 앞면 중앙) ---
    dark = (38, 42, 56, 255)
    mid = (70, 78, 104, 255)
    cx, cy = 512, 640
    d.ellipse((cx - 330, cy - 150, cx - 30, cy + 215), fill=dark)   # 왼쪽 그립
    d.ellipse((cx + 30, cy - 150, cx + 330, cy + 215), fill=dark)   # 오른쪽 그립
    d.rounded_rectangle((cx - 300, cy - 175, cx + 300, cy + 75), 120, fill=dark)  # 몸통

    # 십자키
    w, l = 44, 100
    d.rounded_rectangle((cx - 210 - l, cy - 55 - w // 2 + 0, cx - 210 + l, cy - 55 + w // 2), 12, fill=(235, 238, 245, 255))
    d.rounded_rectangle((cx - 210 - w // 2, cy - 55 - l, cx - 210 + w // 2, cy - 55 + l), 12, fill=(235, 238, 245, 255))

    # 버튼 4개
    bx, by, r, off = cx + 205, cy - 55, 30, 62
    for (dx, dy, c) in ((0, -off, (80, 200, 120, 255)), (off, 0, (235, 80, 80, 255)),
                        (0, off, (80, 150, 240, 255)), (-off, 0, (250, 210, 70, 255))):
        d.ellipse((bx + dx - r, by + dy - r, bx + dx + r, by + dy + r), fill=c)

    # 가운데 작은 버튼
    for dx in (-45, 45):
        d.rounded_rectangle((cx + dx - 28, cy - 100, cx + dx + 28, cy - 80), 10, fill=mid)
    return im


if __name__ == "__main__":
    im = build()
    sizes = [(256, 256), (128, 128), (64, 64), (48, 48), (32, 32), (24, 24), (16, 16)]
    im.resize((256, 256), Image.LANCZOS).save("assets/game.ico", sizes=sizes)
    im.resize((256, 256), Image.LANCZOS).save("assets/game.png")
    print("ok")
