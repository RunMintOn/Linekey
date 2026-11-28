// Draws the sheet and tray menu-bar mark as an 18 pt template image at @2x.
import AppKit

let size = 36
let grid: CGFloat = 24
let unit = CGFloat(size) / grid
let output = URL(fileURLWithPath: "assets/img/caret-tray.png")

let bitmap = NSBitmapImageRep(
    bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size,
    bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true,
    isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0
)!
NSGraphicsContext.saveGraphicsState()
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: bitmap)
let context = NSGraphicsContext.current!.cgContext
context.clear(CGRect(x: 0, y: 0, width: size, height: size))
context.scaleBy(x: unit, y: unit)
context.translateBy(x: 0, y: grid)
context.scaleBy(x: 1, y: -1)

let mark = CGMutablePath()

// Tilted sheet.
mark.move(to: CGPoint(x: 6.11, y: 4.8))
mark.addQuadCurve(to: CGPoint(x: 6.79, y: 3.83), control: CGPoint(x: 5.96, y: 3.98))
mark.addLine(to: CGPoint(x: 15.99, y: 2.2))
mark.addQuadCurve(to: CGPoint(x: 16.93, y: 2.86), control: CGPoint(x: 16.78, y: 2.06))
mark.addLine(to: CGPoint(x: 18.39, y: 10.57))
mark.addLine(to: CGPoint(x: 7.58, y: 12.57))
mark.closeSubpath()

// Tray with a slanted opening under the sheet.
mark.move(to: CGPoint(x: 4.21, y: 10.58))
mark.addLine(to: CGPoint(x: 5.58, y: 10.58))
mark.addLine(to: CGPoint(x: 6.22, y: 13.99))
mark.addLine(to: CGPoint(x: 19.97, y: 11.52))
mark.addQuadCurve(to: CGPoint(x: 21.08, y: 12.46), control: CGPoint(x: 21.08, y: 11.32))
mark.addLine(to: CGPoint(x: 21.08, y: 18.75))
mark.addQuadCurve(to: CGPoint(x: 19.45, y: 20.38), control: CGPoint(x: 21.08, y: 20.38))
mark.addLine(to: CGPoint(x: 4.41, y: 20.38))
mark.addQuadCurve(to: CGPoint(x: 2.83, y: 18.8), control: CGPoint(x: 2.83, y: 20.38))
mark.addLine(to: CGPoint(x: 2.83, y: 12.09))
mark.addQuadCurve(to: CGPoint(x: 4.21, y: 10.58), control: CGPoint(x: 2.83, y: 10.58))
mark.closeSubpath()

func addSlot(from start: CGPoint, to end: CGPoint, radius: CGFloat) {
    let dx = end.x - start.x
    let dy = end.y - start.y
    let transform = CGAffineTransform(translationX: start.x, y: start.y).rotated(by: atan2(dy, dx))
    let slot = CGRect(x: -radius, y: -radius, width: hypot(dx, dy) + 2 * radius, height: 2 * radius)
    mark.addRoundedRect(in: slot, cornerWidth: radius, cornerHeight: radius, transform: transform)
}

// Even-odd filling leaves the text lines and handle transparent for system tinting.
addSlot(from: CGPoint(x: 9.09, y: 6.895), to: CGPoint(x: 14.98, y: 5.815), radius: 0.77)
addSlot(from: CGPoint(x: 9.68, y: 9.73), to: CGPoint(x: 13.36, y: 9.05), radius: 0.72)
addSlot(from: CGPoint(x: 9.32, y: 17.5), to: CGPoint(x: 14.68, y: 17.5), radius: 0.85)
context.setFillColor(NSColor.black.cgColor)
context.addPath(mark)
context.fillPath(using: .evenOdd)

NSGraphicsContext.restoreGraphicsState()
try bitmap.representation(using: .png, properties: [:])!.write(to: output)
print("\(output.path) — \(size)×\(size)")
