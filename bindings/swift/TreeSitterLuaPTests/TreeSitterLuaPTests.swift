import XCTest
import SwiftTreeSitter
import TreeSitterLuaP

final class TreeSitterLuaPTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_luap())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Lua Patterns grammar")
    }
}
