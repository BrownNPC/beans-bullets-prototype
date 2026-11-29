package mf

import (
	"unsafe"
)

type Number interface {
	int | float32 | float64
}

// Vec2 type
type Vec2 struct {
	X float64
	Y float64
}

// V - Returns new Vector2
func V3[T, U, V Number](x T, y U, z V) Vec3 {
	return Vec3{float64(x), float64(y), float64(z)}
}

// V2 - Returns new Vector2
func V2[T, U Number](x T, y U) Vec2 {
	return Vec2{float64(x), float64(y)}
}

// Vec3 type
type Vec3 struct {
	X float64
	Y float64
	Z float64
}

// GetAxis will return a value from specified axis.
func (v *Vec3) GetAxis(axis int) float64 {
	return (*[3]float64)(unsafe.Pointer(&v.X))[axis]
}

// SetAxis will set the axis to the specified value
func (v *Vec3) SetAxis(axis int, value float64) {
	(*[3]float64)(unsafe.Pointer(&v.X))[axis] = value
}

// AddAxis is a += operation on the specified axis.
func (v *Vec3) AddAxis(axis int, value float64) {
	(*[3]float64)(unsafe.Pointer(&v.X))[axis] += value
}

// NewVector3 - Returns new Vector3
func NewVector3(x, y, z float64) Vec3 {
	return Vec3{x, y, z}
}

// Vector4 type
type Vector4 struct {
	X float64
	Y float64
	Z float64
	W float64
}

// NewVector4 - Returns new Vector4
func NewVector4(x, y, z, w float64) Vector4 {
	return Vector4{x, y, z, w}
}

// Matrix type (OpenGL style 4x4 - right handed, column major)
type Matrix struct {
	M0, M4, M8, M12  float64
	M1, M5, M9, M13  float64
	M2, M6, M10, M14 float64
	M3, M7, M11, M15 float64
}

// NewMatrix - Returns new Matrix
func NewMatrix(m0, m4, m8, m12, m1, m5, m9, m13, m2, m6, m10, m14, m3, m7, m11, m15 float64) Matrix {
	return Matrix{m0, m4, m8, m12, m1, m5, m9, m13, m2, m6, m10, m14, m3, m7, m11, m15}
}

// Mat2 type (used for polygon shape rotation matrix)
type Mat2 struct {
	M00 float64
	M01 float64
	M10 float64
	M11 float64
}

// NewMat2 - Returns new Mat2
func NewMat2(m0, m1, m10, m11 float64) Mat2 {
	return Mat2{m0, m1, m10, m11}
}

// Quaternion, 4 components (Vector4 alias)
type Quaternion = Vector4

// NewQuaternion - Returns new Quaternion
func NewQuaternion(x, y, z, w float64) Quaternion {
	return Quaternion{x, y, z, w}
}

// MultiplyVector2 - Multiplies a vector by a matrix 2x2
func (m Mat2) MultiplyVector2(vector Vec2) Vec2 {
	return Mat2MultiplyVector2(m, vector)
}

// Transpose - Returns the transpose of a given matrix 2x2
func (m Mat2) Transpose() Mat2 {
	return Mat2Transpose(m)
}

// Add - Add two matrices
func (m Matrix) Add(right Matrix) Matrix {
	return MatrixAdd(m, right)
}

// Decompose - Decompose a transformation matrix into its rotational, translational and scaling components
func (m Matrix) Decompose(translation *Vec3, rotation *Quaternion, scale *Vec3) {
	MatrixDecompose(m, translation, rotation, scale)
}

// Determinant - Compute matrix determinant
func (m Matrix) Determinant() float64 {
	return MatrixDeterminant(m)
}

// Invert - Invert provided matrix
func (m Matrix) Invert() Matrix {
	return MatrixInvert(m)
}

// Multiply - Returns two matrix multiplication
func (m Matrix) Multiply(right Matrix) Matrix {
	return MatrixMultiply(m, right)
}

// Normalize - Normalize provided matrix
func (m Matrix) Normalize() Matrix {
	return MatrixNormalize(m)
}

// Subtract - Subtract two matrices (left - right)
func (m Matrix) Subtract(right Matrix) Matrix {
	return MatrixSubtract(m, right)
}

// ToFloat - Converts Matrix to float64 slice
func (m Matrix) ToFloat() []float64 {
	return MatrixToFloat(m)
}

// ToFloatV - Get float array of matrix data
func (m Matrix) ToFloatV() [16]float64 {
	return MatrixToFloatV(m)
}

// Trace - Returns the trace of the matrix (sum of the values along the diagonal)
func (m Matrix) Trace() float64 {
	return MatrixTrace(m)
}

// Transpose - Transposes provided matrix
func (m Matrix) Transpose() Matrix {
	return MatrixTranspose(m)
}

// Add - Add two quaternions
func (q Quaternion) Add(q2 Quaternion) Quaternion {
	return QuaternionAdd(q, q2)
}

// AddValue - Add quaternion and float value
func (q Quaternion) AddValue(add float64) Quaternion {
	return QuaternionAddValue(q, add)
}

// Divide - Divide two quaternions
func (q Quaternion) Divide(q2 Quaternion) Quaternion {
	return QuaternionDivide(q, q2)
}

// Equals - Check whether two given quaternions are almost equal
func (q Quaternion) Equals(p Quaternion) bool {
	return QuaternionEquals(q, p)
}

// Invert - Invert provided quaternion
func (q Quaternion) Invert() Quaternion {
	return QuaternionInvert(q)
}

// Length - Compute the length of a quaternion
func (q Quaternion) Length() float64 {
	return QuaternionLength(q)
}

// Lerp - Calculate linear interpolation between two quaternions
func (q Quaternion) Lerp(q2 Quaternion, amount float64) Quaternion {
	return QuaternionLerp(q, q2, amount)
}

// Multiply - Calculate two quaternion multiplication
func (q Quaternion) Multiply(q2 Quaternion) Quaternion {
	return QuaternionMultiply(q, q2)
}

// Nlerp - Calculate slerp-optimized interpolation between two quaternions
func (q Quaternion) Nlerp(q2 Quaternion, amount float64) Quaternion {
	return QuaternionNlerp(q, q2, amount)
}

// Normalize - Normalize provided quaternion
func (q Quaternion) Normalize() Quaternion {
	return QuaternionNormalize(q)
}

// Scale - Scale quaternion by float value
func (q Quaternion) Scale(mul float64) Quaternion {
	return QuaternionScale(q, mul)
}

// Slerp - Calculates spherical linear interpolation between two quaternions
func (q Quaternion) Slerp(q2 Quaternion, amount float64) Quaternion {
	return QuaternionSlerp(q, q2, amount)
}

// Subtract - Subtract two quaternions
func (q Quaternion) Subtract(q2 Quaternion) Quaternion {
	return QuaternionSubtract(q, q2)
}

// SubtractValue - Subtract quaternion and float value
func (q Quaternion) SubtractValue(sub float64) Quaternion {
	return QuaternionSubtractValue(q, sub)
}

// ToAxisAngle - Returns the rotation angle and axis for a given quaternion
func (q Quaternion) ToAxisAngle(outAxis *Vec3, outAngle *float64) {
	QuaternionToAxisAngle(q, outAxis, outAngle)
}

// ToEuler - Get the Euler angles equivalent to quaternion (roll, pitch, yaw)
// NOTE: Angles are returned in a Vector3 struct in radians
func (q Quaternion) ToEuler() Vec3 {
	return QuaternionToEuler(q)
}

// ToMatrix - Returns a matrix for a given quaternion
func (q Quaternion) ToMatrix() Matrix {
	return QuaternionToMatrix(q)
}

// Transform - Transform a quaternion given a transformation matrix
func (q Quaternion) Transform(mat Matrix) Quaternion {
	return QuaternionTransform(q, mat)
}

// V2 operations (vector 2 operations)

// PointsAt - Get direction from A pointing to B (normalized).
// (b-a).norm()
func (v Vec2) PointsAt(b Vec2) Vec2 {
	return b.Sub(v).Norm()
}

// MoveTowards - Move towards target vector by provided distance.
// It does not overshoot past target.
func (v Vec2) MoveTowards(target Vec2, maxDistance float64) Vec2 {
	return Vector2MoveTowards(v, target, maxDistance)
}

// Add - Add two vectors (v1 + v2)
func (v Vec2) Add(v2 Vec2) Vec2 {
	return Vector2Add(v, v2)
}

// AddValue - Add vector and float value
func (v Vec2) AddValue(add float64) Vec2 {
	return Vector2AddValue(v, add)
}

// Angle - Calculate angle from two vectors in Turns
// NOTE: Coordinate system convention: positive X right, positive Y down,
// positive angles appear clockwise, and negative angles appear counterclockwise
func (v Vec2) Angle(v2 Vec2) float64 {
	return Vector2Angle(v, v2)
}

// Clamp - Clamp the components of the vector between min and max values specified by the given vectors
func (v Vec2) Clamp(min Vec2, max Vec2) Vec2 {
	return Vector2Clamp(v, min, max)
}

// ClampValue - Clamp the magnitude of the vector between two min and max values
func (v Vec2) ClampValue(min float64, max float64) Vec2 {
	return Vector2ClampValue(v, min, max)
}

// CrossProduct - Calculate two vectors cross product
func (v Vec2) CrossProduct(v2 Vec2) float64 {
	return Vector2CrossProduct(v, v2)
}

// Distance - Calculate distance between two vectors
func (v Vec2) Distance(v2 Vec2) float64 {
	return Vector2Distance(v, v2)
}

// DistanceSqr - Calculate square distance between two vectors
func (v Vec2) DistanceSqr(v2 Vec2) float64 {
	return Vector2DistanceSqr(v, v2)
}

// Divide - Divide vector by vector
func (v Vec2) Divide(v2 Vec2) Vec2 {
	return Vector2Divide(v, v2)
}

// DotProduct - Calculate two vectors dot product
func (v Vec2) DotProduct(v2 Vec2) float64 {
	return Vector2DotProduct(v, v2)
}

// Equals - Check whether two given vectors are almost equal
func (v Vec2) Equals(q Vec2) bool {
	return Vector2Equals(v, q)
}

// Invert - Invert the given vector
func (v Vec2) Invert() Vec2 {
	return Vector2Invert(v)
}

// Length - Calculate vector length
func (v Vec2) Length() float64 {
	return Vector2Length(v)
}

// LengthSqr - Calculate vector square length
func (v Vec2) LengthSqr() float64 {
	return Vector2LengthSqr(v)
}

// Lerp - Calculate linear interpolation between two vectors
func (v Vec2) Lerp(v2 Vec2, amount float64) Vec2 {
	return Vector2Lerp(v, v2, amount)
}

// LineAngle - Calculate angle defined by a two vectors line
// NOTE: Parameters need to be normalized. Current implementation should be aligned with glm::angle
func (v Vec2) LineAngle(end Vec2) float64 {
	return Vector2LineAngle(v, end)
}

// Multiply - Multiply vector by vector
func (v Vec2) Multiply(v2 Vec2) Vec2 {
	return Vector2Multiply(v, v2)
}

// Negate - Negate vector
func (v Vec2) Negate() Vec2 {
	return Vector2Negate(v)
}

// Norm - Norm provided vector
func (v Vec2) Norm() Vec2 {
	return Vector2Normalize(v)
}

// ScaleUnit - Normalize then Scale
func (v Vec2) ScaleUnit(scale float64) Vec2 {
	return v.Norm().Scale(scale)
}

// Reflect - Calculate reflected vector to normal
func (v Vec2) Reflect(normal Vec2) Vec2 {
	return Vector2Reflect(v, normal)
}

// Rotate - Rotate vector by angle
func (v Vec2) Rotate(angle float64) Vec2 {
	return Vector2Rotate(v, angle)
}

// Scale - Scale vector (multiply by value)
func (v Vec2) Scale(scale float64) Vec2 {
	return Vector2Scale(v, scale)
}

// Sub - Sub two vectors (v1 - v2)
func (v Vec2) Sub(v2 Vec2) Vec2 {
	return Vector2Subtract(v, v2)
}

// SubtractValue - Subtract vector by float value
func (v Vec2) SubtractValue(sub float64) Vec2 {
	return Vector2SubtractValue(v, sub)
}

// Vec3 methods

// Add - Add two vectors
func (v Vec3) Add(v2 Vec3) Vec3 {
	return Vector3Add(v, v2)
}

// AddValue - Add vector and float value
func (v Vec3) AddValue(add float64) Vec3 {
	return Vector3AddValue(v, add)
}

// Angle - Calculate angle between two vectors
func (v Vec3) Angle(v2 Vec3) float64 {
	return Vector3Angle(v, v2)
}

// Barycenter - Barycenter coords for p in triangle abc
func (v Vec3) Barycenter(a, b, c Vec3) Vec3 {
	return Vector3Barycenter(v, a, b, c)
}

// Clamp - Clamp the components of the vector between min and max values specified by the given vectors
func (v Vec3) Clamp(min Vec3, max Vec3) Vec3 {
	return Vector3Clamp(v, min, max)
}

// ClampValue - Clamp the magnitude of the vector between two values
func (v Vec3) ClampValue(min float64, max float64) Vec3 {
	return Vector3ClampValue(v, min, max)
}

// CrossProduct - Calculate two vectors cross product
func (v Vec3) CrossProduct(v2 Vec3) Vec3 {
	return Vector3CrossProduct(v, v2)
}

// Distance - Calculate distance between two vectors
func (v Vec3) Distance(v2 Vec3) float64 {
	return Vector3Distance(v, v2)
}

// DistanceSqr - Calculate square distance between two vectors
func (v Vec3) DistanceSqr(v2 Vec3) float64 {
	return Vector3DistanceSqr(v, v2)
}

// Divide - Divide vector by vector
func (v Vec3) Divide(v2 Vec3) Vec3 {
	return Vector3Divide(v, v2)
}

// DotProduct - Calculate two vectors dot product
func (v Vec3) DotProduct(v2 Vec3) float64 {
	return Vector3DotProduct(v, v2)
}

// Equals - Check whether two given vectors are almost equal
func (v Vec3) Equals(q Vec3) bool {
	return Vector3Equals(v, q)
}

// Invert - Invert the given vector
func (v Vec3) Invert() Vec3 {
	return Vector3Invert(v)
}

// Length - Calculate vector length
func (v Vec3) Length() float64 {
	return Vector3Length(v)
}

// LengthSqr - Calculate vector square length
func (v Vec3) LengthSqr() float64 {
	return Vector3LengthSqr(v)
}

// Lerp - Calculate linear interpolation between two vectors
func (v Vec3) Lerp(v2 Vec3, amount float64) Vec3 {
	return Vector3Lerp(v, v2, amount)
}

// Max - Return max value for each pair of components
func (v Vec3) Max(vec2 Vec3) Vec3 {
	return Vector3Max(v, vec2)
}

// Min - Return min value for each pair of components
func (v Vec3) Min(vec2 Vec3) Vec3 {
	return Vector3Min(v, vec2)
}

// Multiply - Multiply vector by vector
func (v Vec3) Multiply(v2 Vec3) Vec3 {
	return Vector3Multiply(v, v2)
}

// Negate - Negate provided vector (invert direction)
func (v Vec3) Negate() Vec3 {
	return Vector3Negate(v)
}

// Norm - Norm provided vector
func (v Vec3) Norm() Vec3 {
	return Vector3Normalize(v)
}

// Perpendicular - Calculate one vector perpendicular vector
func (v Vec3) Perpendicular() Vec3 {
	return Vector3Perpendicular(v)
}

// Project - Calculate the projection of the vector v1 on to v2
func (v Vec3) Project(v2 Vec3) Vec3 {
	return Vector3Project(v, v2)
}

// Reflect - Calculate reflected vector to normal
func (v Vec3) Reflect(normal Vec3) Vec3 {
	return Vector3Reflect(v, normal)
}

// Refract - Compute the direction of a refracted ray
//
// v: normalized direction of the incoming ray
// n: normalized normal vector of the interface of two optical media
// r: ratio of the refractive index of the medium from where the ray comes to the refractive index of the medium on the other side of the surface
func (v Vec3) Refract(n Vec3, r float64) Vec3 {
	return Vector3Refract(v, n, r)
}

// Reject - Calculate the rejection of the vector v1 on to v2
func (v Vec3) Reject(v2 Vec3) Vec3 {
	return Vector3Reject(v, v2)
}

// RotateByAxisAngle - Rotates a vector around an axis
func (v Vec3) RotateByAxisAngle(axis Vec3, angle float64) Vec3 {
	return Vector3RotateByAxisAngle(v, axis, angle)
}

// RotateByQuaternion - Transform a vector by quaternion rotation
func (v Vec3) RotateByQuaternion(q Quaternion) Vec3 {
	return Vector3RotateByQuaternion(v, q)
}

// Scale - Scale provided vector
func (v Vec3) Scale(scale float64) Vec3 {
	return Vector3Scale(v, scale)
}

// Subtract - Subtract two vectors
func (v Vec3) Subtract(v2 Vec3) Vec3 {
	return Vector3Subtract(v, v2)
}

// SubtractValue - Subtract vector by float value
func (v Vec3) SubtractValue(sub float64) Vec3 {
	return Vector3SubtractValue(v, sub)
}

// ToFloat - Converts Vector3 to float64 slice
func (v Vec3) ToFloat() []float64 {
	return Vector3ToFloat(v)
}

// ToFloatV - Get Vector3 as float array
func (v Vec3) ToFloatV() [3]float64 {
	return Vector3ToFloatV(v)
}

// Transform - Transforms a Vector3 by a given Matrix
func (v Vec3) Transform(mat Matrix) Vec3 {
	return Vector3Transform(v, mat)
}

// Unproject - Projects a Vector3 from screen space into object space
// NOTE: We are avoiding calling other raymath functions despite available
func (v Vec3) Unproject(projection Matrix, view Matrix) Vec3 {
	return Vector3Unproject(v, projection, view)
}
