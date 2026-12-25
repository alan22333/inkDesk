cask "inkdesk" do
  version "0.2.0"
  sha256 "c3d93ee0515425e6543d6fd1470da23389779bf4a9633af15724dee3f978da32"

  url "https://github.com/alan22333/inkDesk/releases/download/v#{version}/InkDesk-#{version}-macOS-arm64.zip"
  name "InkDesk"
  desc "Local-first desktop studio for static blogs (Hexo, Hugo, Jekyll, Docusaurus, VitePress, Astro, Eleventy)"
  homepage "https://github.com/alan22333/inkDesk"

  depends_on arch: :arm64
  depends_on macos: ">= :monterey"

  app "inkdesk.app"

  caveats do
    <<~EOS
      InkDesk is ad-hoc signed and not notarised. If macOS blocks the first launch,
      right-click inkdesk.app and choose Open, or allow it under
      System Settings -> Privacy & Security.
      You can also install without quarantine:
        brew install --cask --no-quarantine inkdesk
    EOS
  end
end
