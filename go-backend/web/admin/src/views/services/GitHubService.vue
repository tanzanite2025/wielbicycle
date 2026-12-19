<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="GitHub 部署说明"
      description="本项目使用 Docker 运行，代码通过 GitHub 管理和发布。按下面的流程操作即可完成首次部署和日常更新。"
    />

    <section class="border bg-card p-5">
      <h2 class="text-base font-black">先理解这套系统怎么运行</h2>
      <p class="mt-2 text-sm leading-6 text-muted-foreground">
        GitHub 用来保存源代码、记录版本并触发发布流程。服务器不直接运行 GitHub 上的源代码，而是运行由 GitHub Actions 构建好的 Docker 镜像。Docker Compose 负责把前台、后台 API、管理后台、数据库和 Redis 组合起来运行。
      </p>
      <div class="mt-4 grid gap-3 md:grid-cols-3">
        <div class="border border-dashed p-4">
          <p class="text-sm font-black">1. GitHub</p>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">保存代码。代码提交到 master 分支后进入发布流程。</p>
        </div>
        <div class="border border-dashed p-4">
          <p class="text-sm font-black">2. GitHub Actions</p>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">检查代码并构建 Docker 镜像，发布到镜像仓库。</p>
        </div>
        <div class="border border-dashed p-4">
          <p class="text-sm font-black">3. Docker 服务器</p>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">拉取指定版本的镜像，通过 Docker Compose 启动系统。</p>
        </div>
      </div>
    </section>

    <section class="border bg-card p-5">
      <h2 class="text-base font-black">拿到系统后的首次部署</h2>
      <ol class="mt-3 list-decimal space-y-3 pl-5 text-sm leading-6">
        <li>把项目代码放到你自己的 GitHub 仓库，并保留完整的目录结构。</li>
        <li>在准备好的 Linux Docker 服务器上获取代码，进入项目根目录。</li>
        <li>复制生产环境配置文件，填写数据库、Redis、域名、密钥和邮件等必要配置。</li>
        <li>确认 Docker 和 Docker Compose 可用后执行部署脚本。脚本会获取代码、拉取镜像、执行迁移并启动服务。</li>
      </ol>
      <pre class="mt-4 overflow-x-auto border bg-muted/30 p-4 font-mono text-xs leading-6"><code>git clone &lt;你的 GitHub 仓库地址&gt;
cd wielbicycle
cp deployment/production.env.example deployment/production.env
# 编辑 deployment/production.env，填写实际配置
chmod +x deploy.sh
./deploy.sh</code></pre>
      <p class="mt-3 text-[14px] leading-5 text-muted-foreground">生产配置文件只放在服务器上，密钥不要提交到 GitHub。</p>
    </section>

    <section class="border bg-card p-5">
      <h2 class="text-base font-black">以后发布代码的固定流程</h2>
      <ol class="mt-3 list-decimal space-y-3 pl-5 text-sm leading-6">
        <li>在本地修改代码并完成必要检查。</li>
        <li>提交代码并推送到 GitHub 的 master 分支。</li>
        <li>等待 GitHub Actions 完成检查和 Docker 镜像构建。</li>
        <li>在服务器执行 <code class="border bg-muted px-1.5 py-0.5 font-mono text-xs">./deploy.sh</code>，服务器会拉取对应提交的镜像并重启服务。</li>
        <li>打开前台、管理后台和健康检查地址，确认新版本已经生效。</li>
      </ol>
      <p class="mt-3 text-[14px] leading-5 text-muted-foreground">代码修改在本地或 GitHub 工作流中完成，服务器上的容器只负责运行已经发布的镜像。</p>
    </section>

    <section class="border bg-card p-5">
      <h2 class="text-base font-black">项目目录应该看哪里</h2>
      <div class="mt-3 grid gap-3 text-sm md:grid-cols-2">
        <div class="border border-dashed p-4">
          <code class="font-mono font-bold">go-backend/</code>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">Go API 和后台业务服务。</p>
        </div>
        <div class="border border-dashed p-4">
          <code class="font-mono font-bold">nuxt-i18n/</code>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">客户前台页面。</p>
        </div>
        <div class="border border-dashed p-4">
          <code class="font-mono font-bold">go-backend/web/admin/</code>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">后台管理页面。</p>
        </div>
        <div class="border border-dashed p-4">
          <code class="font-mono font-bold">compose.prod.yml</code>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">生产环境的 Docker 服务编排。</p>
        </div>
        <div class="border border-dashed p-4">
          <code class="font-mono font-bold">.github/workflows/publish-images.yml</code>
          <p class="mt-1 text-[14px] leading-5 text-muted-foreground">GitHub Actions 的检查和 Docker 镜像发布流程。</p>
        </div>
      </div>
    </section>

    <section class="border border-amber-300 bg-amber-50 p-5 text-sm text-amber-950">
      <h2 class="font-black">遇到版本没有更新时</h2>
      <p class="mt-2 leading-6">按顺序确认 GitHub 提交已经进入 master、GitHub Actions 已成功完成、服务器执行了 deploy.sh，并查看 Docker Compose 的服务状态。按这条链路检查，就能知道问题是在代码提交、镜像构建还是服务器部署阶段。</p>
    </section>
  </div>
</template>

<script setup lang="ts">
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
</script>
