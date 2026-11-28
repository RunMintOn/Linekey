// Run from the repository root to render the 1024 px application icon.
import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers

let size = 1024
let output = URL(fileURLWithPath: CommandLine.arguments.dropFirst().first ?? "assets/img/caret.png")
let plateBounds = CGRect(x: 56.43, y: 56.43, width: 1141.14, height: 1141.14)
let bodySize: CGFloat = 824
let margin = (CGFloat(size) - bodySize) / 2
let scale = bodySize / plateBounds.width

guard let colorSpace = CGColorSpace(name: CGColorSpace.sRGB),
      let context = CGContext(
        data: nil, width: size, height: size, bitsPerComponent: 8, bytesPerRow: size * 4,
        space: colorSpace, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
      ) else {
    fatalError("Cannot create an sRGB icon canvas")
}

context.clear(CGRect(x: 0, y: 0, width: size, height: size))
context.translateBy(x: margin, y: CGFloat(size) - margin)
context.scaleBy(x: scale, y: -scale)
context.translateBy(x: -plateBounds.minX, y: -plateBounds.minY)

func ink(_ red: CGFloat, _ green: CGFloat, _ blue: CGFloat) -> CGColor {
    CGColor(srgbRed: red / 255, green: green / 255, blue: blue / 255, alpha: 1)
}

let plate = CGPath(
    roundedRect: plateBounds,
    cornerWidth: 288.42, cornerHeight: 288.42, transform: nil
)
context.setFillColor(ink(114, 32, 62))
context.addPath(plate)
context.fillPath()

// The right-hand opening and short line both expose the same flat background.
let sheet = CGMutablePath()
sheet.addLines(between: [
    CGPoint(x: 257, y: 240), CGPoint(x: 997, y: 240), CGPoint(x: 997, y: 557),
    CGPoint(x: 648, y: 557), CGPoint(x: 542, y: 673), CGPoint(x: 997, y: 673),
    CGPoint(x: 997, y: 1014), CGPoint(x: 257, y: 1014),
])
sheet.closeSubpath()
sheet.addRect(CGRect(x: 369, y: 395, width: 321, height: 62))
context.setFillColor(ink(253, 225, 213))
context.addPath(sheet)
context.fillPath(using: .evenOdd)

guard let image = context.makeImage(),
      let destination = CGImageDestinationCreateWithURL(output as CFURL, UTType.png.identifier as CFString, 1, nil)
else {
    fatalError("Cannot create PNG at \(output.path)")
}
CGImageDestinationAddImage(destination, image, nil)
guard CGImageDestinationFinalize(destination) else {
    fatalError("Cannot write PNG at \(output.path)")
}
print("\(output.path) — \(size)×\(size)")
