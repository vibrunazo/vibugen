// The renderer, textures and font renderer of a headless IKEMEN GO: every call does nothing. Generated from
// render.go's Renderer and Texture interfaces (IKEMEN GO v1.0.0) for spike S2.

package main

import mgl "github.com/go-gl/mathgl/mgl32"

type s2Renderer struct{}

type s2Texture struct{ w, h int32 }

type s2Font struct{}

func (r *s2Renderer) GetName() string { return "vibugen s2 headless" }

func (r *s2Renderer) DebugInfo() string { return *new(string) }

func (r *s2Renderer) Init() {}

func (r *s2Renderer) Close() {}

func (r *s2Renderer) BeginFrame(clearColor bool) {}

func (r *s2Renderer) EndFrame() {}

func (r *s2Renderer) Await() {}

func (r *s2Renderer) IsModelEnabled() bool { return *new(bool) }

func (r *s2Renderer) IsShadowEnabled() bool { return *new(bool) }

func (r *s2Renderer) LoadCustomSpriteShader(shaderName string, shaderData []byte) uint32 { return *new(uint32) }

func (r *s2Renderer) UnloadCustomSpriteShader(shaderName string) {}

func (r *s2Renderer) SetSpritePipeline(shaderName string) {}

func (r *s2Renderer) SetCustomUniforms(params [16]float32) {}

func (r *s2Renderer) NeedsGrabPass() bool { return *new(bool) }

func (r *s2Renderer) ResolveBackBuffer() Texture { return &s2Texture{} }

func (r *s2Renderer) EnableBlending(eq BlendEquation, src, dst BlendFunc) {}

func (r *s2Renderer) DisableBlending() {}

func (r *s2Renderer) prepareShadowMapPipeline(bufferIndex uint32) {}

func (r *s2Renderer) setShadowMapPipeline(doubleSided, invertFrontFace, useUV, useNormal, useTangent, useVertColor, useJoint0, useJoint1 bool, numVertices, vertAttrOffset uint32) {}

func (r *s2Renderer) ReleaseShadowPipeline() {}

func (r *s2Renderer) prepareModelPipeline(bufferIndex uint32, env *Environment) {}

func (r *s2Renderer) SetModelPipeline(eq BlendEquation, src, dst BlendFunc, depthTest, depthMask, doubleSided, invertFrontFace, useUV, useNormal, useTangent, useVertColor, useJoint0, useJoint1, useOutlineAttribute bool, numVertices, vertAttrOffset uint32) {}

func (r *s2Renderer) SetMeshOutlinePipeline(invertFrontFace bool, meshOutline float32) {}

func (r *s2Renderer) ReleaseModelPipeline() {}

func (r *s2Renderer) newTexture(width, height, depth int32, filter bool) (t Texture) { return &s2Texture{w: width, h: height} }

func (r *s2Renderer) newPaletteTexture() (t Texture) { return &s2Texture{} }

func (r *s2Renderer) newModelTexture(width, height, depth int32, filter bool) (t Texture) { return &s2Texture{w: width, h: height} }

func (r *s2Renderer) newDataTexture(width, height int32) (t Texture) { return &s2Texture{w: width, h: height} }

func (r *s2Renderer) newHDRTexture(width, height int32) (t Texture) { return &s2Texture{w: width, h: height} }

func (r *s2Renderer) newCubeMapTexture(widthHeight int32, mipmap bool, lowestMipLevel int32) (t Texture) { return &s2Texture{w: widthHeight, h: widthHeight} }

func (r *s2Renderer) ReadPixels(data []uint8, width, height int) {}

func (r *s2Renderer) EnableScissor(x, y, width, height int32) {}

func (r *s2Renderer) DisableScissor() {}

func (r *s2Renderer) SetUniformI(name string, val int) {}

func (r *s2Renderer) SetUniformF(name string, values ...float32) {}

func (r *s2Renderer) SetUniformFv(name string, values []float32) {}

func (r *s2Renderer) SetUniformMatrix(name string, value []float32) {}

func (r *s2Renderer) SetTexture(name string, tex Texture) {}

func (r *s2Renderer) SetModelUniformI(name string, val int) {}

func (r *s2Renderer) SetModelUniformF(name string, values ...float32) {}

func (r *s2Renderer) SetModelUniformFv(name string, values []float32) {}

func (r *s2Renderer) SetModelUniformMatrix(name string, value []float32) {}

func (r *s2Renderer) SetModelUniformMatrix3(name string, value []float32) {}

func (r *s2Renderer) SetModelTexture(name string, t Texture) {}

func (r *s2Renderer) SetShadowMapUniformI(name string, val int) {}

func (r *s2Renderer) SetShadowMapUniformF(name string, values ...float32) {}

func (r *s2Renderer) SetShadowMapUniformFv(name string, values []float32) {}

func (r *s2Renderer) SetShadowMapUniformMatrix(name string, value []float32) {}

func (r *s2Renderer) SetShadowMapUniformMatrix3(name string, value []float32) {}

func (r *s2Renderer) SetShadowMapTexture(name string, t Texture) {}

func (r *s2Renderer) SetShadowFrameTexture(i uint32) {}

func (r *s2Renderer) SetShadowFrameCubeTexture(i uint32) {}

func (r *s2Renderer) SetVertexData(values ...float32) {}

func (r *s2Renderer) SetModelVertexData(bufferIndex uint32, values []byte) {}

func (r *s2Renderer) SetModelIndexData(bufferIndex uint32, values ...uint32) {}

func (r *s2Renderer) RenderQuad() {}

func (r *s2Renderer) RenderElements(mode PrimitiveMode, count, offset int) {}

func (r *s2Renderer) RenderShadowMapElements(mode PrimitiveMode, count, offset int) {}

func (r *s2Renderer) RenderCubeMap(envTexture Texture, cubeTexture Texture) {}

func (r *s2Renderer) RenderFilteredCubeMap(distribution int32, cubeTexture Texture, filteredTexture Texture, mipmapLevel, sampleCount int32, roughness float32) {}

func (r *s2Renderer) RenderLUT(distribution int32, cubeTexture Texture, lutTexture Texture, sampleCount int32) {}

func (r *s2Renderer) PerspectiveProjectionMatrix(angle, aspect, near, far float32) mgl.Mat4 { return mgl.Ident4() }

func (r *s2Renderer) OrthographicProjectionMatrix(left, right, bottom, top, near, far float32) mgl.Mat4 { return mgl.Ident4() }

func (r *s2Renderer) SetVSync(interval int) {}

func (r *s2Renderer) NewWorkerThread() bool { return *new(bool) }

func (t *s2Texture) SetData(data []byte) {}

func (t *s2Texture) SetSubData(data []byte, x, y, width, height, stride int32) {}

func (t *s2Texture) SetDataG(data []byte, mag, min, ws, wt TextureSamplingParam) {}

func (t *s2Texture) SetPixelData(data []float32) {}

func (t *s2Texture) IsValid() bool { return true }

func (t *s2Texture) GetWidth() int32 { return t.w }

func (t *s2Texture) GetHeight() int32 { return t.h }

func (t *s2Texture) CopyData(src *Texture) {}

func (f *s2Font) Init(renderer interface{}) {}

func (f *s2Font) LoadFont(file string, scale int32, windowWidth int, windowHeight int) (interface{}, error) {
	return nil, nil
}
